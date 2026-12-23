package hfscmcp

import (
	"bytes"
	"context"
	"log/slog"
	"regexp"
	"strings"
	"testing"

	"github.com/maccavelli/go-mcp-lib/mcp"
	p "github.com/maccavelli/go-mcp-lib/protocol"

	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc"
)

// brokerPreviewCall delivers an image with Preview on the broker route (a
// child with its own Store and a grant) under logger, and returns the result.
func brokerPreviewCall(t *testing.T, logger *slog.Logger) toolResult {
	t.Helper()
	b := startBroker(t, newStore(t, storeOpts{}), 0, nil)
	own := newStore(t, storeOpts{derivers: []hfsc.Deriver{&stubDeriver{}}})
	child := newServer(t, nil)
	mustf(t, Live(child, Options{Authority: "hfsc-child", BrokerEndpoint: b.endpoint, Store: own, Logger: logger}), "Live")
	data := randomBytes(5000)
	producerTool(t, child, "produce", func(ctx context.Context, req *mcp.ToolRequest) (*p.CallToolResult, error) {
		return Deliver(ctx, req, bytes.NewReader(data), spec("c.png", "image/png", ""),
			DeliveryPolicy{Mode: ModeLink, Preview: true})
	})
	_, g := b.grantMeta(t, "aud-a")
	res, err := connect(t, child, nil, nil, nil).CallToolWithParams(deadline(t), &p.CallToolRequestParams{Name: "produce",
		Meta: p.RequestMetaObject{Additional: grantAdditional(g)}})
	mustf(t, err, "brokered produce")
	return toolOf(t, res)
}

// TestPreviewSkipLogged (row G73, with G68): the broker route's skipped preview
// logs one record through Options.Logger, naming neither a URI nor a digest; a
// nil Logger logs nothing, not even through the default logger, and the call
// answers as before.
func TestPreviewSkipLogged(t *testing.T) {
	var buf bytes.Buffer
	res := brokerPreviewCall(t, newTraceLogger(&buf))
	link := linkOf(t, "with a logger", res)
	if res.IsError || len(res.Content) != 2 {
		t.Errorf("FAIL with a logger: isError %v, %d blocks; want the link and its summary only", res.IsError, len(res.Content))
	}
	out := captured(&buf)
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if out == "" || len(lines) != 1 {
		t.Fatalf("FAIL with a logger: %d records (%q); want exactly one", len(lines), out)
	}
	if !strings.Contains(lines[0], "preview") {
		t.Errorf("FAIL the record does not name the preview skip: %q", lines[0])
	}
	if strings.Contains(lines[0], "mcp://") || strings.Contains(lines[0], link.URI) ||
		regexp.MustCompile(`[0-9a-f]{32}`).MatchString(lines[0]) || strings.Contains(lines[0], "sha256") {
		t.Errorf("FAIL the record carries a URI or a digest: %q", lines[0])
	}

	// A nil Logger: nothing logged, through the default logger either, no panic.
	var def bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(newTraceLogger(&def))
	t.Cleanup(func() { slog.SetDefault(prev) })
	res = brokerPreviewCall(t, nil)
	if res.IsError || !hasLink(res) || len(res.Content) != 2 {
		t.Errorf("FAIL nil Logger: isError %v, link %v, %d blocks; want the link and its summary only", res.IsError,
			hasLink(res), len(res.Content))
	}
	if got := captured(&def); got != "" {
		t.Errorf("FAIL nil Logger: the default logger got %q; want nothing", got)
	}
}
