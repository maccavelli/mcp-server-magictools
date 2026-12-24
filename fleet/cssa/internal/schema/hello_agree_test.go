package schema_test

import (
	"encoding/json"
	jsonv2 "encoding/json/v2"
	"strings"
	"testing"

	"github.com/google/jsonschema-go/jsonschema"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/wire"
)

// helloSchemaID is HelloParams.json's $id in the schema bundle.
const helloSchemaID = "https://github.com/maccavelli/mcp-server-magictools/fleet/cssa/schema/1/HelloParams.json"

// documented is the one divergence A24 documents (0044 G42): the integer
// literal forms the schema's "integer" admits and DecodeHello refuses.
var documented = map[string]bool{"interval 10.0": true, "interval 1e1": true, "interval 1.0e1": true}

// agreeHello is a hello's params as JSON text with one member's value
// replaced, added, or removed ("").
func agreeHello(edits map[string]string) string {
	order := []string{"protocols", "profiles", "encodings", "credentialId", "clientNonce", "schemaHash", "instanceId", "expectedIntervalSeconds"}
	vals := map[string]string{
		"protocols": `["cssa/1"]`, "profiles": `["default"]`, "encodings": `["identity"]`,
		"credentialId": `"` + strings.Repeat("0a", 16) + `"`, "clientNonce": `"` + strings.Repeat("ab", 32) + `"`,
		"schemaHash": `"` + strings.Repeat("cd", 32) + `"`, "instanceId": `"` + strings.Repeat("ef", 16) + `"`, "expectedIntervalSeconds": "10",
	}
	for k, v := range edits {
		if _, ok := vals[k]; !ok {
			order = append(order, k)
		}
		vals[k] = v
	}
	var parts []string
	for _, k := range order {
		if v := vals[k]; v != "" {
			parts = append(parts, `"`+k+`":`+v)
		}
	}
	return "{" + strings.Join(parts, ",") + "}"
}

// TestCSSAHelloSchemaDecoderAgree is row A24's agreement test (record pass
// 23): one table of hellos, valid and invalid, through the committed
// HelloParams.json and through CSSA's DecodeHello; every disagreement is in
// the documented set, and any other fails, naming the hello.
func TestCSSAHelloSchemaDecoderAgree(t *testing.T) {
	bundle, err := wire.SchemaBundle()
	if err != nil {
		t.Fatal(err)
	}
	var docs map[string]json.RawMessage
	if err := json.Unmarshal(bundle, &docs); err != nil {
		t.Fatal(err)
	}
	var s jsonschema.Schema
	if err := json.Unmarshal(docs[helloSchemaID], &s); err != nil {
		t.Fatalf("HelloParams.json: %v", err)
	}
	rs, err := s.Resolve(nil)
	if err != nil {
		t.Fatal(err)
	}
	p, err := wire.CSSAProtocol()
	if err != nil {
		t.Fatal(err)
	}
	hellos := map[string]string{
		"producer":             agreeHello(nil),
		"reader":               agreeHello(map[string]string{"instanceId": "", "expectedIntervalSeconds": ""}),
		"logs profile":         agreeHello(map[string]string{"profiles": `["logs"]`}),
		"instanceId only":      agreeHello(map[string]string{"expectedIntervalSeconds": ""}),
		"interval 2":           agreeHello(map[string]string{"expectedIntervalSeconds": "2"}),
		"interval 30":          agreeHello(map[string]string{"expectedIntervalSeconds": "30"}),
		"interval 1":           agreeHello(map[string]string{"expectedIntervalSeconds": "1"}),
		"interval 31":          agreeHello(map[string]string{"expectedIntervalSeconds": "31"}),
		"interval 10.0":        agreeHello(map[string]string{"expectedIntervalSeconds": "10.0"}),
		"interval 1e1":         agreeHello(map[string]string{"expectedIntervalSeconds": "1e1"}),
		"interval 1.0e1":       agreeHello(map[string]string{"expectedIntervalSeconds": "1.0e1"}),
		"interval 10.5":        agreeHello(map[string]string{"expectedIntervalSeconds": "10.5"}),
		"interval string":      agreeHello(map[string]string{"expectedIntervalSeconds": `"10"`}),
		"interval -0":          agreeHello(map[string]string{"expectedIntervalSeconds": "-0"}),
		"schemaHash missing":   agreeHello(map[string]string{"schemaHash": ""}),
		"credentialId missing": agreeHello(map[string]string{"credentialId": ""}),
		"clientNonce missing":  agreeHello(map[string]string{"clientNonce": ""}),
		"credentialId upper":   agreeHello(map[string]string{"credentialId": `"` + strings.Repeat("0A", 16) + `"`}),
		"instanceId short":     agreeHello(map[string]string{"instanceId": `"abc"`}),
		"schemaHash long":      agreeHello(map[string]string{"schemaHash": `"` + strings.Repeat("cd", 33) + `"`}),
		"unknown grantId":      agreeHello(map[string]string{"grantId": `"` + strings.Repeat("0", 32) + `"`}),
		"unknown role":         agreeHello(map[string]string{"role": `"producer"`}),
		"two protocols":        agreeHello(map[string]string{"protocols": `["cssa/1","cssa/1"]`}),
		"no profile":           agreeHello(map[string]string{"profiles": `[]`}),
		"profile other":        agreeHello(map[string]string{"profiles": `["spool"]`}),
		"encoding deflate":     agreeHello(map[string]string{"encodings": `["deflate"]`}),
		"instanceId null":      agreeHello(map[string]string{"instanceId": "null"}),
		"interval null":        agreeHello(map[string]string{"expectedIntervalSeconds": "null"}),
		"protocols null":       agreeHello(map[string]string{"protocols": "null"}),
		"profile element null": agreeHello(map[string]string{"profiles": "[null]"}),
		"schemaHash null":      agreeHello(map[string]string{"schemaHash": "null"}),
		"duplicate schemaHash": strings.TrimSuffix(agreeHello(nil), "}") + `,"schemaHash":"` + strings.Repeat("cd", 32) + `"}`,
		"not an object":        `["cssa/1"]`,
	}
	diverged := map[string]bool{}
	for name, text := range hellos {
		var inst any
		schemaOK := jsonv2.Unmarshal([]byte(text), &inst) == nil && rs.Validate(inst) == nil
		_, err := p.DecodeHello([]byte(text))
		decoderOK := err == nil
		if schemaOK == decoderOK {
			continue
		}
		if documented[name] && schemaOK && !decoderOK {
			diverged[name] = true
			continue
		}
		t.Errorf("FAIL %s: the schema says %v and DecodeHello says %v, outside the documented set: %s", name, schemaOK, decoderOK, text)
	}
	for name := range documented {
		if !diverged[name] {
			t.Errorf("FAIL the documented divergence %s did not diverge", name)
		}
	}
}
