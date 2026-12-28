package wire

import (
	jsonv2 "encoding/json/v2"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/schema"
)

// TestControlAuditSchemaVectors is 0047 row V52 (with V47's enum, V63's
// refusedCode cell, V65's out-of-enum replyKind, SL3's undeclared member and
// U22's pattern): the committed cssa.control.audit document passes the
// catalog dialect (ParseSchema: S13, S23); every live variant combination's
// minimal valid instance and its generated plants agree with jsonschema-go;
// the named cases below are each judged as the MADR's A.4 tables say; and the
// Go payload type's members are the document's properties. Every failure is
// one FAIL line naming its case, and the run goes on. The tables against the
// MADR are scripts/check_catalog_schemas.py's read.
func TestControlAuditSchemaVectors(t *testing.T) {
	raw, ok := catalogDocs(t)["events/"+EventControlAudit]
	if !ok {
		t.Fatalf("FAIL no committed %s document", EventControlAudit)
	}
	if _, err := cssa.ParseSchema(cssa.SchemaID(EventControlAudit), raw); err != nil {
		t.Fatalf("FAIL ParseSchema: %v", err)
	}
	d, err := schema.Parse(raw, schema.Options{})
	if err != nil {
		t.Fatalf("FAIL schema.Parse: %v", err)
	}
	valid, plants := 0, 0
	inValid := map[string]bool{}
	for _, v := range schema.Vectors(d) {
		if v.Valid {
			valid++
			combo, _, _ := strings.Cut(v.Name, "/")
			for _, title := range strings.Split(combo, "+") {
				inValid[title] = true
			}
		} else {
			plants++
		}
		if why := schema.CheckVector(d, v); why != "" {
			t.Errorf("FAIL vector %s: %s", v.Name, why)
		}
	}
	t.Logf("%d valid instances, %d plants", valid, plants)
	// Every variant of every facet is live: each takes part in at least one
	// valid instance (A.4's facet checks: disjoint, covering, live).
	var facets struct {
		AllOf []struct {
			Title string `json:"title"`
			OneOf []struct {
				Title string `json:"title"`
			} `json:"oneOf"`
		} `json:"allOf"`
	}
	if err := jsonv2.Unmarshal(raw, &facets, jsonv2.RejectUnknownMembers(false)); err != nil {
		t.Fatal(err)
	}
	variants := 0
	for _, f := range facets.AllOf {
		for _, v := range f.OneOf {
			variants++
			if !inValid[v.Title] {
				t.Errorf("FAIL facet %s variant %s is in no valid instance", f.Title, v.Title)
			}
		}
	}
	if variants != 27 || plants == 0 {
		t.Errorf("FAIL %d variants (A.4 has 27: effect 15, actor 8, terms 4) and %d plants", variants, plants)
	}

	const id, prior, sess = "0123456789abcdef0123456789abcdef", "fedcba9876543210fedcba9876543210", "00112233445566778899aabbccddeeff"
	with := func(base map[string]any, set map[string]any, drop ...string) map[string]any {
		out := maps.Clone(base)
		maps.Copy(out, set)
		for _, k := range drop {
			delete(out, k)
		}
		return out
	}
	dashboardDial := map[string]any{"auditId": id, "cause": "dial", "outcome": "applied", "surface": "dashboard", "target": "srv",
		"fromSeverity": 9, "toSeverity": 5, "configuredSeverity": 9, "sessionId": sess, "reason": "look", "requestedSeverity": 5, "ttlSeconds": 600}
	malformed := map[string]any{"auditId": id, "cause": "producer_refused", "surface": "dashboard", "target": "srv", "replyKind": "malformed",
		"refusedCode": 3010, "priorAuditId": prior, "sessionId": sess, "reason": "look"}
	deferred := map[string]any{"auditId": id, "cause": "dial", "outcome": "deferred", "surface": "tool", "tool": "analyze_system_logs",
		"target": "srv", "targetState": "not_running", "configuredSeverity": 9, "requestedSeverity": 5, "ttlSeconds": 900}
	refused := map[string]any{"auditId": id, "cause": "dial", "outcome": "refused", "surface": "tool", "tool": "update_config",
		"target": "srv", "fromSeverity": 9, "configuredSeverity": 9, "refusedCode": 3004, "requestedSeverity": 1}
	shutdown := map[string]any{"auditId": id, "cause": "shutdown", "surface": "dashboard", "target": "srv",
		"fromSeverity": 5, "toSeverity": 9, "configuredSeverity": 9}
	cases := []struct {
		name  string
		inst  map[string]any
		valid bool
	}{
		{"a dashboard dial applied", dashboardDial, true},
		{"U22: a 31-hex auditId", with(dashboardDial, map[string]any{"auditId": id[:31]}), false},
		{"U22: an upper-case auditId", with(dashboardDial, map[string]any{"auditId": strings.ToUpper(id)}), false},
		{"SL3: protocolVersion, undeclared", with(dashboardDial, map[string]any{"protocolVersion": "2026-07-28"}), false},
		{"V63: a malformed reply with 3010", malformed, true},
		{"V63: a malformed reply without refusedCode", with(malformed, nil, "refusedCode"), false},
		{"V63: a malformed reply with 3001", with(malformed, map[string]any{"refusedCode": 3001}), false},
		{"V60: a malformed reply carrying a floor", with(malformed, map[string]any{"toSeverity": 5}), false},
		{"V60: a malformed dashboard reply without priorAuditId", with(malformed, nil, "priorAuditId"), false},
		{"V65: a replyKind outside the enum", with(malformed, map[string]any{"replyKind": "garbled"}), false},
		{"a deferred agent dial", deferred, true},
		{"V52: deferred without targetState", with(deferred, nil, "targetState"), false},
		{"a refused agent dial", refused, true},
		{"V52: a refusal carrying toSeverity", with(refused, map[string]any{"toSeverity": 9}), false},
		{"V47: a dashboard dial ended at shutdown", shutdown, true},
		{"V47: shutdown with ttlSeconds", with(shutdown, map[string]any{"ttlSeconds": 600}), false},
		{"config with surface dashboard", with(shutdown, map[string]any{"cause": "config", "outcome": "applied"}), false},
	}
	for _, c := range cases {
		b, err := jsonv2.Marshal(c.inst)
		if err != nil {
			t.Fatal(err)
		}
		err = d.Validate(b)
		if (err == nil) != c.valid {
			t.Errorf("FAIL %s: valid %v, want %v (%v)", c.name, err == nil, c.valid, err)
		}
	}

	var doc struct {
		Properties map[string]any `json:"properties"`
	}
	if err := jsonv2.Unmarshal(raw, &doc, jsonv2.RejectUnknownMembers(false)); err != nil {
		t.Fatal(err)
	}
	var goNames []string
	for _, f := range fields(payloadTypes["events/"+EventControlAudit]) {
		goNames = append(goNames, f.name)
	}
	if got, want := slices.Sorted(slices.Values(goNames)), slices.Sorted(maps.Keys(doc.Properties)); !slices.Equal(got, want) {
		t.Errorf("FAIL ControlAudit's members %v, the document's properties %v", got, want)
	}
}
