package hfscmcp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/maccavelli/go-mcp-lib/mcp"
	p "github.com/maccavelli/go-mcp-lib/protocol"

	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc"
	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc/broker"
)

func textSource(n int) []byte { return bytes.Repeat([]byte("t"), n) }

func toolNames(t *testing.T, cs *mcp.ClientSession) []string {
	t.Helper()
	res, err := cs.ListTools(deadline(t))
	mustf(t, err, "tools/list")
	var names []string
	for _, tool := range res.Tools {
		names = append(names, tool.Name)
	}
	return names
}

func templateCount(t *testing.T, cs *mcp.ClientSession) int {
	t.Helper()
	res, err := cs.ListResourceTemplates(deadline(t))
	mustf(t, err, "resources/templates/list")
	return len(res.ResourceTemplates)
}

// TestLiveConfiguresChild (row G60): a child under a broker calls Live alone.
// Its server lists no hfsc_ tool or resource template, and a tool's Deliver
// under a grant reaches the broker at the configured endpoint.
func TestLiveConfiguresChild(t *testing.T) {
	b := startBroker(t, newStore(t, storeOpts{}), 0, nil)
	child := newServer(t, nil)
	mustf(t, Live(child, Options{Authority: "hfsc-child", BrokerEndpoint: b.endpoint}), "Live")
	data := textSource(2000)
	producerTool(t, child, "produce", func(ctx context.Context, req *mcp.ToolRequest) (*p.CallToolResult, error) {
		return Deliver(ctx, req, bytes.NewReader(data), spec("out.txt", "text/plain", ""), DeliveryPolicy{Mode: ModeLink})
	})
	cs := connect(t, child, nil, nil, nil)
	for _, name := range toolNames(t, cs) {
		if strings.HasPrefix(name, "hfsc_") {
			t.Errorf("FAIL the child lists %s", name)
		}
	}
	if n := templateCount(t, cs); n != 0 {
		t.Errorf("FAIL the child lists %d resource templates, want 0", n)
	}
	_, g := b.grantMeta(t, "aud-a")
	res, err := cs.CallToolWithParams(deadline(t), &p.CallToolRequestParams{Name: "produce",
		Meta: p.RequestMetaObject{Additional: grantAdditional(g)}})
	mustf(t, err, "produce")
	link := linkOf(t, "the child's Deliver under a grant", toolOf(t, res))
	if !strings.HasPrefix(link.URI, "mcp://"+brokerAuthority+"/hfsc/") {
		t.Errorf("FAIL link %q does not name the broker", link.URI)
	}
	if u := b.store.Usage(); u.Objects != 1 {
		t.Errorf("FAIL the broker's store holds %d objects, want 1", u.Objects)
	}
}

// TestDeliverWithoutLiveFails (row G60): on a server that never called Live,
// Deliver and IngesterFor each return an error, and nothing is ingested.
func TestDeliverWithoutLiveFails(t *testing.T) {
	store := newStore(t, storeOpts{})
	server := newServer(t, nil)
	var deliverErr, ingesterErr error
	var ing hfsc.Ingester
	producerTool(t, server, "produce", func(ctx context.Context, req *mcp.ToolRequest) (*p.CallToolResult, error) {
		res, err := Deliver(ctx, req, bytes.NewReader(textSource(100)), spec("a.txt", "text/plain", ""), DeliveryPolicy{})
		deliverErr = err
		var release func() error
		ing, release, ingesterErr = IngesterFor(ctx)
		if release != nil {
			_ = release()
		}
		return res, err
	})
	cs := connect(t, server, nil, nil, nil)
	if _, err := cs.CallTool(deadline(t), "produce", nil); err != nil {
		t.Fatal(err)
	}
	if deliverErr == nil {
		t.Error("FAIL Deliver without Live returned no error")
	}
	if ingesterErr == nil || ing != nil {
		t.Errorf("FAIL IngesterFor without Live = %v, %v; want an error", ing, ingesterErr)
	}
	if u := store.Usage(); u.Objects != 0 || u.Publications != 0 {
		t.Errorf("FAIL the store holds %d objects", u.Objects)
	}
}

// TestLiveTwiceFailsRequest (row G64): a second Live on one server fails each
// request with -32603 and calls no handler; Live then RegisterTools is the same
// mistake; one Live serves.
func TestLiveTwiceFailsRequest(t *testing.T) {
	store := newStore(t, storeOpts{})
	r := put(t, store, textSource(100), spec("a.txt", "text/plain", "aud-a"))
	uri := objURI(testAuthority, r.Publication.ID)
	opts := Options{Authority: testAuthority, Store: store, Audience: "aud-a"}
	var resourceCalls atomic.Int64
	cases := []struct {
		name  string
		setup func(s *mcp.Server) error
		fails bool
	}{
		{"Live twice", func(s *mcp.Server) error {
			if err := Live(s, opts); err != nil {
				return err
			}
			if err := Live(s, opts); err != nil {
				return err
			}
			// A resource the read can reach: go-mcp-lib refuses a URI no
			// registration matches before any user link runs.
			return mcp.AddResourceTemplate(s, &mcp.ResourceTemplateRegistration{Name: "probe",
				URITemplate: "mcp://" + testAuthority + "/hfsc/{publication}"},
				func(context.Context, *mcp.ResourceRequest) (*p.ReadResourceResult, error) {
					resourceCalls.Add(1)
					return nil, errors.New("probe handler ran")
				})
		}, true},
		{"Live then RegisterTools", func(s *mcp.Server) error {
			if err := Live(s, opts); err != nil {
				return err
			}
			return RegisterTools(s, store, opts)
		}, true},
		{"RegisterTools alone", func(s *mcp.Server) error { return RegisterTools(s, store, opts) }, false},
	}
	for _, c := range cases {
		server := newServer(t, nil)
		if err := c.setup(server); err != nil {
			t.Fatalf("FAIL %s: setup returned %v, want nil", c.name, err)
		}
		pr := producerTool(t, server, "produce", func(context.Context, *mcp.ToolRequest) (*p.CallToolResult, error) {
			return mcp.TextResult("ran"), nil
		})
		rc := rawServer(t, server)
		call := rc.tool(t, "produce", map[string]any{}, "")
		read := rc.read(t, uri)
		if c.fails {
			wantInternal(t, c.name+": tools/call", call)
			wantInternal(t, c.name+": resources/read", read)
			if n := pr.calls.Load(); n != 0 {
				t.Errorf("FAIL %s: the tool handler ran %d times", c.name, n)
			}
			if n := resourceCalls.Load(); n != 0 {
				t.Errorf("FAIL %s: the resource handler ran %d times", c.name, n)
			}
			continue
		}
		if call.Error != nil || read.Error != nil {
			t.Errorf("FAIL %s: call %+v read %+v, want both served", c.name, call.Error, read.Error)
		}
	}
	// One Live, then a tool: served.
	server := newServer(t, nil)
	mustf(t, Live(server, opts), "Live")
	pr := producerTool(t, server, "produce", func(context.Context, *mcp.ToolRequest) (*p.CallToolResult, error) {
		return mcp.TextResult("ran"), nil
	})
	if call := rawServer(t, server).tool(t, "produce", map[string]any{}, ""); call.Error != nil || pr.calls.Load() != 1 {
		t.Errorf("FAIL one Live: %+v, calls %d", call.Error, pr.calls.Load())
	}
}

// TestNoChildHFSCTools (row M16): RegisterTools refuses under a broker
// endpoint and registers nothing; a child's Live registers no hfsc_ tool or
// resource template.
func TestNoChildHFSCTools(t *testing.T) {
	store := newStore(t, storeOpts{})
	refused := newServer(t, nil)
	if err := RegisterTools(refused, store, Options{Authority: testAuthority, BrokerEndpoint: "hfsc-test-endpoint", Store: store}); err == nil {
		t.Error("FAIL RegisterTools under a broker endpoint returned nil")
	}
	child := newServer(t, nil)
	mustf(t, Live(child, Options{Authority: testAuthority, BrokerEndpoint: "hfsc-test-endpoint"}), "Live")
	for name, server := range map[string]*mcp.Server{"refused RegisterTools": refused, "child Live": child} {
		cs := connect(t, server, nil, nil, nil)
		for _, tool := range toolNames(t, cs) {
			if strings.HasPrefix(tool, "hfsc_") {
				t.Errorf("FAIL %s: lists %s", name, tool)
			}
		}
		if n := templateCount(t, cs); n != 0 {
			t.Errorf("FAIL %s: lists %d resource templates", name, n)
		}
	}
	// Control: a standalone server's RegisterTools registers the four tools
	// and three templates.
	standalone := newServer(t, nil)
	mustf(t, RegisterTools(standalone, store, Options{Authority: testAuthority, Store: store}), "RegisterTools")
	cs := connect(t, standalone, nil, nil, nil)
	if got := strings.Join(toolNames(t, cs), ","); got != "hfsc_describe,hfsc_export,hfsc_find,hfsc_read" {
		t.Errorf("FAIL standalone tools %q", got)
	}
	if n := templateCount(t, cs); n != 3 {
		t.Errorf("FAIL standalone lists %d templates, want 3", n)
	}
}

// layerRecorder records what every go-mcp-lib layer sees of a request.
type layerRecorder struct {
	mu    sync.Mutex
	seen  map[string][]string
	diags []string
}

func (r *layerRecorder) layer(name string) mcp.Middleware {
	return func(next mcp.MethodHandler) mcp.MethodHandler {
		return func(ctx context.Context, method string, req mcp.Request) (any, error) {
			view := req.Parameters()
			body, _ := json.Marshal(view)
			_, redacted := mcp.RedactedMeta(ctx, grantKey)
			r.mu.Lock()
			r.seen[name] = append(r.seen[name], fmt.Sprintf("%s %+v %v", body, view, redacted))
			r.mu.Unlock()
			return next(ctx, method, req)
		}
	}
}

func (r *layerRecorder) diagnostic(_ context.Context, d mcp.Diagnostic) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.diags = append(r.diags, fmt.Sprintf("%s %s %v", d.Event, d.Detail, d.Cause))
}

func (r *layerRecorder) check(t *testing.T, leg string, needles []string, layers []string, logs string) {
	t.Helper()
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, layer := range layers {
		views := r.seen[layer]
		if len(views) == 0 {
			t.Errorf("FAIL %s: the %s layer did not run", leg, layer)
		}
		for _, v := range views {
			for _, n := range needles {
				if strings.Contains(v, n) {
					t.Errorf("FAIL %s: the %s layer sees %q", leg, layer, n)
				}
			}
			if strings.HasSuffix(v, " true") {
				t.Errorf("FAIL %s: RedactedMeta answers in the %s layer", leg, layer)
			}
		}
	}
	for _, d := range r.diags {
		for _, n := range needles {
			if strings.Contains(d, n) {
				t.Errorf("FAIL %s: a diagnostic carries %q", leg, n)
			}
		}
	}
	for _, n := range needles {
		if strings.Contains(logs, n) {
			t.Errorf("FAIL %s: the trace log capture carries %q", leg, n)
		}
	}
}

// TestGrantHiddenFromEveryLayer (rows G8, G60): with the grant in
// Meta.Additional, an Observation layer, an Authorize layer, an Admission
// layer, a user link, the Diagnostics sink and a trace-level log capture see
// no grant key or value, and the tool's delivery path reads the grant through
// RedactedMeta, its three members equal to those sent. Run once through
// RegisterTools and once through Live alone.
func TestGrantHiddenFromEveryLayer(t *testing.T) {
	var logs bytes.Buffer
	b := startBroker(t, newStore(t, storeOpts{}), 0, &logs)
	for _, leg := range []string{"RegisterTools", "Live"} {
		rec := &layerRecorder{seen: map[string][]string{}}
		server := newServer(t, rec.diagnostic)
		mustf(t, server.Observation(rec.layer("observation")), "Observation")
		mustf(t, server.Authorize(rec.layer("authorize")), "Authorize")
		mustf(t, server.Admission(rec.layer("admission")), "Admission")
		mustf(t, server.UseMiddleware(rec.layer("user link")), "UseMiddleware")
		store := newStore(t, storeOpts{})
		if leg == "RegisterTools" {
			mustf(t, RegisterTools(server, store, Options{Authority: testAuthority, Store: store}), "RegisterTools")
		} else {
			mustf(t, Live(server, Options{Authority: "hfsc-child", BrokerEndpoint: b.endpoint}), "Live")
		}
		mustf(t, server.UseMiddleware(rec.layer("inner user link")), "UseMiddleware")
		var got grant
		var ok bool
		producerTool(t, server, "produce", func(ctx context.Context, req *mcp.ToolRequest) (*p.CallToolResult, error) {
			got, ok = grantFrom(ctx)
			return Deliver(ctx, req, bytes.NewReader(textSource(500)), spec("g.txt", "text/plain", ""), DeliveryPolicy{Mode: ModeLink})
		})
		_, g := b.grantMeta(t, "aud-a")
		cs := connect(t, server, nil, nil, nil)
		res, err := cs.CallToolWithParams(deadline(t), &p.CallToolRequestParams{Name: "produce",
			Meta: p.RequestMetaObject{Additional: grantAdditional(g)}})
		mustf(t, err, "%s: produce", leg)
		if tr := toolOf(t, res); tr.IsError {
			t.Errorf("FAIL %s: Deliver answered isError: %s", leg, errText(tr))
		}
		want := grant{ID: g.ID, Secret: g.Secret, ExpiresAt: g.ExpiresAt.UTC().Format(time.RFC3339)}
		if !ok || got != want {
			t.Errorf("FAIL %s: the delivery path read %+v (%v), want %+v", leg, got, ok, want)
		}
		rec.check(t, leg, []string{grantKey, g.ID, g.Secret}, []string{"observation", "authorize", "admission", "user link",
			"inner user link"}, captured(&logs))
	}
}

// TestGrantRoundTripParamsMeta (row A1): the grant sent in the call's params
// _meta under io.github.maccavelli/hfscGrant reaches the delivery path whole.
func TestGrantRoundTripParamsMeta(t *testing.T) {
	server := newServer(t, nil)
	mustf(t, Live(server, Options{Authority: testAuthority}), "Live")
	var got grant
	var ok bool
	producerTool(t, server, "produce", func(ctx context.Context, _ *mcp.ToolRequest) (*p.CallToolResult, error) {
		got, ok = grantFrom(ctx)
		return mcp.TextResult("ok"), nil
	})
	g := broker.Grant{ID: strings.Repeat("ab", 16), Secret: strings.Repeat("A", 43), ExpiresAt: time.Date(2026, 12, 22, 10, 0, 0, 0, time.UTC)}
	cs := connect(t, server, nil, nil, nil)
	_, err := cs.CallToolWithParams(deadline(t), &p.CallToolRequestParams{Name: "produce",
		Meta: p.RequestMetaObject{Additional: grantAdditional(g)}})
	mustf(t, err, "produce")
	want := grant{ID: g.ID, Secret: g.Secret, ExpiresAt: "2026-12-22T10:00:00Z"}
	if !ok || got != want {
		t.Errorf("FAIL the grant read back as %+v (%v), want %+v", got, ok, want)
	}
}

// TestChildHandlerCannotSeeGrant (row A20): the tool handler's own Params hold
// no grant key, while the delivery path reads the grant through RedactedMeta.
func TestChildHandlerCannotSeeGrant(t *testing.T) {
	server := newServer(t, nil)
	mustf(t, Live(server, Options{Authority: testAuthority}), "Live")
	var inParams, viaRedacted bool
	producerTool(t, server, "produce", func(ctx context.Context, req *mcp.ToolRequest) (*p.CallToolResult, error) {
		_, inParams = req.Params.Meta.Additional[grantKey]
		_, viaRedacted = grantFrom(ctx)
		return mcp.TextResult("ok"), nil
	})
	g := broker.Grant{ID: strings.Repeat("cd", 16), Secret: strings.Repeat("B", 43), ExpiresAt: time.Now().Add(time.Hour)}
	cs := connect(t, server, nil, nil, nil)
	_, err := cs.CallToolWithParams(deadline(t), &p.CallToolRequestParams{Name: "produce",
		Meta: p.RequestMetaObject{Additional: grantAdditional(g)}})
	mustf(t, err, "produce")
	if inParams {
		t.Error("FAIL the handler's Params carry the grant key")
	}
	if !viaRedacted {
		t.Error("FAIL the delivery path did not receive the grant")
	}
}

// TestGrantIgnoredWithoutEndpoint (row A11): a server configured with no
// broker endpoint ignores a grant it receives: standalone delivery applies,
// and nothing is dialled.
func TestGrantIgnoredWithoutEndpoint(t *testing.T) {
	store := newStore(t, storeOpts{})
	server := newServer(t, nil)
	mustf(t, RegisterTools(server, store, Options{Authority: testAuthority, Store: store}), "RegisterTools")
	producerTool(t, server, "produce", func(ctx context.Context, req *mcp.ToolRequest) (*p.CallToolResult, error) {
		return Deliver(ctx, req, bytes.NewReader(textSource(40_000)), spec("a.txt", "text/plain", ""), DeliveryPolicy{Mode: ModeLink})
	})
	g := broker.Grant{ID: strings.Repeat("ef", 16), Secret: strings.Repeat("C", 43), ExpiresAt: time.Now().Add(time.Hour)}
	cs := connect(t, server, nil, nil, nil)
	res, err := cs.CallToolWithParams(deadline(t), &p.CallToolRequestParams{Name: "produce",
		Meta: p.RequestMetaObject{Additional: grantAdditional(g)}})
	mustf(t, err, "produce")
	link := linkOf(t, "standalone delivery under an ignored grant", toolOf(t, res))
	if !strings.HasPrefix(link.URI, "mcp://"+testAuthority+"/hfsc/") {
		t.Errorf("FAIL link %q is not the server's own", link.URI)
	}
	if u := store.Usage(); u.Objects != 1 {
		t.Errorf("FAIL the own store holds %d objects, want 1", u.Objects)
	}
}

// TestNoInlineFallbackOnAuthFailure (row A8): when the broker handshake fails
// (a grant the broker does not know), Deliver answers isError; it never falls
// back to inline bytes or to the server's own store.
func TestNoInlineFallbackOnAuthFailure(t *testing.T) {
	b := startBroker(t, newStore(t, storeOpts{}), 0, nil)
	own := newStore(t, storeOpts{})
	server := newServer(t, nil)
	mustf(t, Live(server, Options{Authority: testAuthority, BrokerEndpoint: b.endpoint, Store: own}), "Live")
	producerTool(t, server, "produce", func(ctx context.Context, req *mcp.ToolRequest) (*p.CallToolResult, error) {
		return Deliver(ctx, req, bytes.NewReader(textSource(100)), spec("a.txt", "text/plain", ""), DeliveryPolicy{Mode: ModeAuto})
	})
	unknown := broker.Grant{ID: strings.Repeat("01", 16), Secret: strings.Repeat("D", 43), ExpiresAt: time.Now().Add(time.Hour)}
	cs := connect(t, server, nil, nil, nil)
	res, err := cs.CallToolWithParams(deadline(t), &p.CallToolRequestParams{Name: "produce",
		Meta: p.RequestMetaObject{Additional: grantAdditional(unknown)}})
	mustf(t, err, "produce")
	tr := toolOf(t, res)
	if !tr.IsError {
		t.Errorf("FAIL a failed handshake answered %d blocks, want isError", len(tr.Content))
	}
	for _, blk := range tr.Content {
		if blk.Type != "text" || strings.Contains(blk.Text, "ttttt") {
			t.Errorf("FAIL a failed handshake carried content %q", blk.Type)
		}
	}
	if u := own.Usage(); u.Objects != 0 {
		t.Errorf("FAIL the own store holds %d objects after a failed handshake", u.Objects)
	}
	if u := b.store.Usage(); u.Objects != 0 {
		t.Errorf("FAIL the broker's store holds %d objects", u.Objects)
	}
}
