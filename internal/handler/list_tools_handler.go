package handler

import (
	"context"
	"fmt"
	"log/slog"
	"runtime/debug"
	"strings"

	"github.com/maccavelli/mcp-server-magictools/internal/client"
	"github.com/maccavelli/mcp-server-magictools/internal/config"
	"github.com/maccavelli/mcp-server-magictools/internal/telemetry"
	"github.com/maccavelli/mcp-server-magictools/internal/util"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// ListToolsMiddleware intercepts 'tools/list' to provide robust recovery and aggregation.
func (h *OrchestratorHandler) ListToolsMiddleware(next mcp.MethodHandler) mcp.MethodHandler {
	return (&listToolsLayers{h: h, next: next}).handle
}

// listToolsLayers is the tools/list middleware, one method per layer. It is built once, when the middleware is
// wired, and holds only the handler and the next handler. It is never written after that, so concurrent calls
// share it safely, and it must stay that way: everything that belongs to one call (the request, the tools gathered
// so far) travels as an argument or a result, and nothing is kept between calls, because each call must read the
// session cache afresh.
type listToolsLayers struct {
	h    *OrchestratorHandler
	next mcp.MethodHandler
}

// handle is the method gate and the recover layer. Any method other than tools/list goes straight to next, with no
// recover. For tools/list, whatever a layer below panics with, the client gets an empty list and no error: the
// tools gathered before the panic are discarded with it.
func (l *listToolsLayers) handle(ctx context.Context, method string, req mcp.Request) (result mcp.Result, err error) {
	if method != "tools/list" {
		return l.next(ctx, method, req)
	}
	defer func() {
		if r := recover(); r != nil {
			result, err = recoveredListTools(r), nil
		}
	}()

	tools := l.base(ctx, method, req)
	tools = l.mergeSession(ctx, req, tools)
	return &mcp.ListToolsResult{Tools: tools}, nil
}

// recoveredListTools records a recovered panic and returns the empty list the client is given instead.
func recoveredListTools(r any) mcp.Result {
	telemetry.RecordPanic()
	slog.Error("orchestrator: PANIC RECOVERY during tools/list",
		"panic", r,
		"stack", string(debug.Stack()))
	return &mcp.ListToolsResult{Tools: []*mcp.Tool{}}
}

// base is the base layer: the high-fidelity internal tools the SDK registered with s.AddTool, as next returns them.
// When next fails, or returns a nil result, a result of another type, or a *mcp.ListToolsResult whose Tools slice is
// nil, the error is dropped and the static inventory is served instead. An empty, non-nil slice is a valid answer
// and is kept. A typed nil *mcp.ListToolsResult is a nil result: it takes the fallback, and its Tools is never read
// (0008-MADR row L22 as amended on 2026-12-22; 0052-MADR row W5). The base result's cursor and metadata are not
// carried over.
func (l *listToolsLayers) base(ctx context.Context, method string, req mcp.Request) []*mcp.Tool {
	slog.Log(ctx, util.LevelTrace, "orchestrator: invoking base tools/list handler")
	var tools []*mcp.Tool
	baseRes, err := l.next(ctx, method, req)
	if err == nil {
		if listRes, ok := baseRes.(*mcp.ListToolsResult); ok && listRes != nil {
			tools = listRes.Tools
		}
	}
	if tools == nil {
		tools = l.staticInventory()
	}
	return tools
}

// staticInventory is the fallback of the base layer: one tool per non-nil inventory entry, with its name,
// description and input schema only. The schema is shared with the inventory, not copied and not sanitised
// (registration sanitises it, this path does not). The inventory is replaced by OnConfigReloaded under toolsMu, so
// it is read under the read lock, and only its slice header is copied under it: nothing is called while the lock
// is held, so it cannot take part in a lock cycle.
func (l *listToolsLayers) staticInventory() []*mcp.Tool {
	slog.Warn("orchestrator: base tools/list failed; falling back to static inventory")
	l.h.toolsMu.RLock()
	inventory := l.h.InternalTools
	l.h.toolsMu.RUnlock()
	tools := make([]*mcp.Tool, 0, len(inventory)+20)
	for _, it := range inventory {
		if it == nil {
			continue
		}
		tools = append(tools, &mcp.Tool{
			Name:        it.Name,
			Title:       it.Title,
			Description: it.Description,
			InputSchema: it.InputSchema,
			Annotations: it.Annotations,
		})
	}
	return tools
}

// mergeSession is the dynamic layer. Once the backplane is synced it appends, after the given tools and in the
// session cache's own order, the tools that session has discovered and cached that are not already listed by name.
// It extends and returns the slice it is given, so callers must use the result. The tools are the cached values
// themselves: they are not copied, re-sanitised or capped here (the bound is the cache's own capacity), and the
// cache is only read. Before the sync completes only the base layer is served. A value under the session id that is
// not a tool cache is skipped, with the type assertion's warning, and the given tools are returned (0008-MADR row L18
// as amended on 2026-12-22; 0052-MADR row W2).
func (l *listToolsLayers) mergeSession(ctx context.Context, req mcp.Request, tools []*mcp.Tool) []*mcp.Tool {
	if !l.h.Registry.IsSynced.Load() {
		slog.Log(ctx, util.LevelTrace, "orchestrator: backplane sync in progress; returning base layer only")
		return tools
	}
	lruInterface, ok := l.h.ActiveSessions.Load(listToolsSessionID(req))
	if !ok {
		return tools
	}
	lruCache := lruCacheFromAny(lruInterface)
	if lruCache == nil {
		return tools
	}
	lruTools := lruCache.Values()
	seen := make(map[string]bool)
	for _, t := range tools {
		if t != nil {
			seen[t.Name] = true
		}
	}
	for _, t := range lruTools {
		if t != nil && !seen[t.Name] {
			tools = append(tools, t)
			seen[t.Name] = true
		}
	}
	return tools
}

// listToolsSessionID is the key of the session's tool cache: the request's session id as the SDK reports it, which
// is empty over the stdio and in-memory transports, or active-session when the request carries no session at all.
// An empty id is looked up as is, not mapped to active-session.
func listToolsSessionID(req mcp.Request) string {
	if req != nil && req.GetSession() != nil {
		return req.GetSession().ID()
	}
	return "active-session"
}

func callToolRequestParts(req mcp.Request) (string, map[string]any, bool) {
	switch callReq := req.(type) {
	case *mcp.ServerRequest[*mcp.CallToolParams]:
		if callReq.Params == nil {
			return "", nil, false
		}
		var args map[string]any
		if am, ok := callReq.Params.Arguments.(map[string]any); ok {
			args = am
		} else if callReq.Params.Arguments != nil {
			data := marshalJSONOrEmpty(callReq.Params.Arguments) //nolint:errcheck // safe: SDK-provided value
			unmarshalOrWarn(data, &args)                         //nolint:errcheck // best-effort type coercion fallback
		}
		return callReq.Params.Name, args, true
	case *mcp.CallToolRequest:
		if callReq.Params == nil {
			return "", nil, false
		}
		var args map[string]any
		if len(callReq.Params.Arguments) > 0 {
			unmarshalOrWarn([]byte(callReq.Params.Arguments), &args) //nolint:errcheck // best-effort type coercion fallback
		}
		return callReq.Params.Name, args, true
	default:
		return "", nil, false
	}
}

// CallToolMiddleware intercepts 'tools/call' to correctly route namespaced tool calls.
func (h *OrchestratorHandler) CallToolMiddleware(next mcp.MethodHandler) mcp.MethodHandler {
	return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
		if method != "tools/call" {
			return next(ctx, method, req)
		}

		callName, args, ok := callToolRequestParts(req)
		if !ok {
			return next(ctx, method, req)
		}

		// 🛡️ NAMESPACED ROUTING: If the tool name contains a colon, it's a namespaced sub-server tool.
		if strings.Contains(callName, ":") {
			parts := strings.SplitN(callName, ":", 2)
			serverID, toolName := parts[0], parts[1]

			slog.Info("orchestrator: routing namespaced tool call", "server", serverID, "tool", toolName)

			// 🛡️ LAZY ACTIVATION: Ensure sub-server is running and Ready.
			if srv, ok := h.Registry.GetServer(serverID); !ok || srv.Status != client.StatusReady || srv.Session == nil {
				var targetConfig *config.ServerConfig
				for _, sc := range h.Config.GetManagedServers() {
					if sc.Name == serverID {
						targetConfig = &sc
						break
					}
				}

				if targetConfig == nil {
					return nil, fmt.Errorf("server %q not found in managed config; cannot route to %q", serverID, toolName)
				}

				slog.Info("orchestrator: lazy-activating server for namespaced call", "server", serverID)
				if err := h.Registry.Connect(ctx, targetConfig.Name, targetConfig.Command, targetConfig.Args, targetConfig.Env, targetConfig.Hash()); err != nil {
					return nil, fmt.Errorf("failed to lazy-activate server %s: %w", serverID, err)
				}
			}

			// 🛡️ UNIFIED VALIDATION GATEWAY: Route through ProxyService to ensure namespaced calls
			// receive identical validation, Tier 1 auto-coercion, and argument repair as call_proxy.
			// Without this, direct namespaced calls bypass the entire self-healing pipeline.
			ps := NewProxyService(h)
			urn := serverID + ":" + toolName
			_, _, _, toolRecord, resolveErr := ps.ResolveURN(ctx, urn)
			if resolveErr != nil {
				return nil, fmt.Errorf("namespaced call URN resolution failed for %s: %w", urn, resolveErr)
			}

			if h.Config.ValidateProxyCalls && toolRecord != nil {
				// 0017: ValidateArguments coerces internally; the duplicate
				// CoerceAndStrip call that used to sit here is removed.
				if valErr := ps.ValidateArguments(ctx, urn, toolRecord, args); valErr != nil {
					slog.Warn("orchestrator: namespaced call pre-flight validation failed", keyURN, urn, keyError, valErr)
					return &mcp.CallToolResult{
						IsError: true,
						Content: []mcp.Content{&mcp.TextContent{Text: valErr.Error()}},
					}, nil
				}
			}

			// Route the validated call to the appropriate sub-server on the Backplane.
			// 🛡️ UNIFIED TIMEOUT: Use shared resolution instead of hardcoded 15s.
			timeout := ResolveTimeout(toolRecord)
			res, callErr := h.Registry.CallProxy(ctx, serverID, toolName, args, timeout)
			if callErr != nil {
				return nil, callErr
			}

			// 🛡️ UNIFIED RESPONSE PIPELINE: Apply the same post-processing that
			// call_proxy uses, ensuring namespaced calls get minification, size caps,
			// and telemetry. Without this, raw multi-MB responses flow to the IDE.
			bypassMinification := h.proxyEvaluateSqueezeBypass(urn, false)
			return ps.PostProcessResponse(ctx, res, serverID, toolName, urn, toolRecord, args, bypassMinification)
		}

		// Fallback to standard SDK routing for meta-tools (align_tools, etc.)
		return next(ctx, method, req)
	}
}
