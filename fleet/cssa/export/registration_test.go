package export

import (
	"context"
	"encoding/json/jsontext"
	"errors"
	"strings"
	"testing"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/core"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/wire"
)

// policyDoc is wire's committed cssa.policy.changed document.
func policyDoc(t *testing.T) cssa.Schema {
	t.Helper()
	docs, err := wire.FleetEventSchemas()
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range docs {
		if s.ID == wire.EventPolicyChanged {
			return s
		}
	}
	t.Fatalf("wire has no %s document", wire.EventPolicyChanged)
	return cssa.Schema{}
}

// otherPolicyDoc is another valid document under the same name: its interval
// bound is 60.
func otherPolicyDoc(t *testing.T) cssa.Schema {
	t.Helper()
	s := policyDoc(t)
	doc := strings.Replace(string(s.Document), `"maximum": 30`, `"maximum": 60`, 1)
	if doc == string(s.Document) {
		t.Fatal("the committed document has no interval maximum to change")
	}
	return cssa.Schema{ID: s.ID, Document: jsontext.Value(doc)}
}

func policyEventRec(payload string) cssa.Record {
	return cssa.Record{Time: t0, Scope: cssa.Scope{Name: "cssa"}, Kind: cssa.KindEvent,
		Event: &cssa.EventBody{Name: wire.EventPolicyChanged, Payload: jsontext.Value(payload)}}
}

const validPolicy = `{"trigger":"high_water","admissionFloor":"info","exportIntervalSeconds":4,"shedding":false}`

func newBareEngine(t *testing.T) *cssa.Engine {
	t.Helper()
	e, err := cssa.New(cssa.Options{Namespace: "mcp-test", Service: cssa.Source{ServiceName: "svc"}, Root: t.TempDir(), Clock: newFakeClock()})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = e.Close() })
	return e
}

func exporterOptions(t *testing.T) *cssa.ExporterOptions {
	return &cssa.ExporterOptions{Endpoint: "test-endpoint", Credential: credential(t, testKey(0x10))}
}

// TestPolicyEventRegistration is row P13 (record pass 26; owner ruling
// "export.New registers it (Recommended)"): New registers wire's
// cssa.policy.changed document before it attaches; the same document already
// registered is a no-op; another document under the name is ErrConflict and
// attaches nothing; a payload that breaks the document is refused by Emit;
// an engine with no exporter refuses the event as unregistered.
func TestPolicyEventRegistration(t *testing.T) {
	ctx := context.Background()
	t.Run("fresh engine", func(t *testing.T) {
		e := newBareEngine(t)
		if _, err := New(e, exporterOptions(t)); err != nil {
			t.Fatalf("FAIL New on a fresh engine: %v", err)
		}
		if err := e.Emit(ctx, policyEventRec(validPolicy)); err != nil {
			t.Fatalf("FAIL a valid %s refused after New: %v", wire.EventPolicyChanged, err)
		}
		p, err := e.Stores(core.Mint()).Rings[core.ChannelDefault].Read(0, false, 100, nil)
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, rr := range p.Records {
			rec, err := cssa.DecodeRecord(rr.Body)
			if err != nil {
				t.Fatal(err)
			}
			if rec.Event != nil && rec.Event.Name == wire.EventPolicyChanged && string(rec.Event.Payload) == validPolicy {
				found = true
			}
		}
		if !found {
			t.Errorf("FAIL the admitted %s was not read back from the default ring", wire.EventPolicyChanged)
		}
		for _, bad := range []string{
			`{"trigger":"high_water","admissionFloor":"info","exportIntervalSeconds":0,"shedding":false}`,
			`{"trigger":"high_water","admissionFloor":"info","exportIntervalSeconds":31,"shedding":false}`,
			`{"trigger":"high_water","admissionFloor":"loud","exportIntervalSeconds":1,"shedding":false}`,
		} {
			if err := e.Emit(ctx, policyEventRec(bad)); !errors.Is(err, cssa.ErrInvalid) {
				t.Errorf("FAIL %s accepted or not ErrInvalid: %v", bad, err)
			}
		}
		if err := e.Register(ctx, cssa.Catalog{EventSchemas: []cssa.Schema{otherPolicyDoc(t)}}); !errors.Is(err, cssa.ErrConflict) {
			t.Errorf("FAIL another document registered under %s after New: %v, want ErrConflict", wire.EventPolicyChanged, err)
		}
		if _, err := New(e, exporterOptions(t)); !errors.Is(err, cssa.ErrConflict) {
			t.Errorf("FAIL a second New: %v, want ErrConflict", err)
		}
	})
	t.Run("same document registered first", func(t *testing.T) {
		e := newBareEngine(t)
		if err := e.Register(ctx, cssa.Catalog{EventSchemas: []cssa.Schema{policyDoc(t)}}); err != nil {
			t.Fatal(err)
		}
		if _, err := New(e, exporterOptions(t)); err != nil {
			t.Errorf("FAIL New after the same document was registered: %v, want nil", err)
		}
		if h := e.Health(); h.Upstream == cssa.UpstreamDisabled {
			t.Errorf("FAIL no exporter attached after New succeeded")
		}
	})
	t.Run("another document registered first", func(t *testing.T) {
		e := newBareEngine(t)
		if err := e.Register(ctx, cssa.Catalog{EventSchemas: []cssa.Schema{otherPolicyDoc(t)}}); err != nil {
			t.Fatal(err)
		}
		x, err := New(e, exporterOptions(t))
		if !errors.Is(err, cssa.ErrConflict) || x != nil {
			t.Errorf("FAIL New with another %s document registered: exporter %v, err %v; want ErrConflict", wire.EventPolicyChanged, x != nil, err)
		}
		if h := e.Health(); h.Upstream != cssa.UpstreamDisabled {
			t.Errorf("FAIL Health.Upstream %q after the refused New, want %q: an exporter was attached", h.Upstream, cssa.UpstreamDisabled)
		}
	})
	t.Run("closed engine", func(t *testing.T) {
		e := newBareEngine(t)
		if err := e.Close(); err != nil {
			t.Fatal(err)
		}
		if _, err := New(e, exporterOptions(t)); !errors.Is(err, cssa.ErrClosed) {
			t.Errorf("FAIL New on a closed engine: %v, want ErrClosed", err)
		}
	})
	t.Run("no exporter", func(t *testing.T) {
		e := newBareEngine(t)
		err := e.Emit(ctx, policyEventRec(validPolicy))
		if !errors.Is(err, cssa.ErrInvalid) || !strings.Contains(err.Error(), "no registered schema") {
			t.Errorf("FAIL %s on an engine with no exporter: %v, want refused as having no registered schema", wire.EventPolicyChanged, err)
		}
	})
}
