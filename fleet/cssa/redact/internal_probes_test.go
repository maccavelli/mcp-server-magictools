package redact_test

// The probe set of MagicTools' internal/redact (redact_test.go and
// notification_test.go), copied, run against this package's String (0046-PLAN
// Phase CS1, pass 2, finding C2), with the code review's eight probes that
// the first copy let through. Every failure prints a FAIL line naming its
// case, and the run goes on.

import (
	"fmt"
	"log/slog"
	"math/rand/v2"
	"strings"
	"testing"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/redact"
)

// probe is one input and the substrings that must be gone from String's
// output; keep, when set, must survive.
type probe struct {
	name    string
	in      string
	secrets []string
	keep    string
}

// pemBody is a fake PEM private key; its body line is what must go.
const pemBody = "MIIEvQIBADANBgkqhkiG9w0BAQEFAASCBKcwggSjAgEAAoIBAQC7fakefakefake"

func pemBlock(body string) string {
	return "-----BEGIN PRIVATE KEY-----\n" + body + "\n" + body + "\n-----END PRIVATE KEY-----"
}

// internalProbes are internal/redact's secret classes, refinements, 0021
// coverage and notification cases, and the review's subset probes.
func internalProbes() []probe {
	// Assembled at runtime: a contiguous AIza-format literal in source trips
	// secret scanners even though the value is fake.
	googleKey := "AIza" + "SyA0123456789abcdefghijklmnopqrstuv"
	const sentinel = "SENTINEL-SECRET-9f3ab27c"
	return []probe{
		// TestRedact_SecretClasses.
		{"aws access key id", "key=AKIAIOSFODNN7EXAMPLE end", []string{"AKIAIOSFODNN7EXAMPLE"}, ""},
		{"bare jwt", "tok eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxIn0.abcDEF123 end", []string{"eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxIn0.abcDEF123"}, ""},
		{"github token", "gh ghp_0123456789abcdefghijABCDEFGHIJ end", []string{"ghp_0123456789abcdefghijABCDEFGHIJ"}, ""},
		{"github pat", "x github_pat_0123456789abcdefghij end", []string{"github_pat_0123456789abcdefghij"}, ""},
		{"slack token", "s xoxb-2222-3333-abcdefghij end", []string{"xoxb-2222-3333-abcdefghij"}, ""},
		{"stripe live", "p sk_live_0123456789abcdef0123 end", []string{"sk_live_0123456789abcdef0123"}, ""},
		{"google api key", "g " + googleKey + " end", []string{googleKey}, ""},
		{"pem header", "-----BEGIN RSA PRIVATE KEY----- rest", []string{"BEGIN RSA PRIVATE KEY"}, ""},
		{"password kv", `cfg password=hunter2longvalue end`, []string{"hunter2longvalue"}, ""},
		{"api_key json", `{"api_key":"abcd1234efgh"}`, []string{"abcd1234efgh"}, ""},
		{"legacy token_", "connecting with token_abc123xyz end", []string{"token_abc123xyz"}, ""},
		{"legacy short secret_", "had secret_xyz456 here", []string{"secret_xyz456"}, ""},
		// TestRedact_Refinements.
		{"postgres dsn", "dsn postgres://admin:s3cr3tpw@db.host:5432/app end", []string{"s3cr3tpw"}, "postgres://"},
		{"redis dsn", "redis://:hunter2pass@cache:6379 ok", []string{"hunter2pass"}, "redis://"},
		{"schemeless authorization", "Authorization: ab39f0c2deadbeef0011 done", []string{"ab39f0c2deadbeef0011"}, "Authorization"},
		{"x-api-key header", `X-Api-Key: abcd1234efghijk done`, []string{"abcd1234efghijk"}, ""},
		// TestRedact_BearerLeak.
		{"bearer jwt", "Authorization: Bearer eyJhbGciOi.eyJzdWIi.sigABC123 done", []string{"eyJhbGciOi", "eyJzdWIi", "sigABC123"}, "Authorization:"},
		// TestRedact_Coverage0021.
		{"accessToken", `{"accessToken":"abcd1234efgh5678"}`, []string{"abcd1234efgh5678"}, ""},
		{"refreshToken", `{"refreshToken":"abcd1234efgh5678"}`, []string{"abcd1234efgh5678"}, ""},
		{"idToken", `{"idToken":"abcd1234efgh5678"}`, []string{"abcd1234efgh5678"}, ""},
		{"sessionToken", `{"sessionToken":"abcd1234efgh5678"}`, []string{"abcd1234efgh5678"}, ""},
		{"pem block", "key " + pemBlock(pemBody) + " end", []string{pemBody, "-----END"}, ""},
		{"cookie pairs", "Cookie: a=secret1234; b=secret5678", []string{"secret1234", "secret5678"}, ""},
		{"quoted password", `password="two words here"`, []string{"two", "words", "here"}, ""},
		{"refresh grant form", "grant_type=refresh_token&refresh_token=abc%2Fdef12345", []string{"abc%2Fdef12345"}, ""},
		{"signature", "signature=abcdef123456", []string{"abcdef123456"}, ""},
		{"private_key", `{"private_key":"` + pemBody + `"}`, []string{pemBody}, ""},
		{"google key ending in -", "key " + "AIza" + strings.Repeat("Ab0", 11) + "Cd-" + " given", []string{"Ab0Ab0Ab0Ab0Ab0Ab0Ab0Ab0Ab0Ab0Ab0Cd-"}, ""},
		// TestNotificationRedaction_SDKPort.
		{"notification bearer", "Authorization: Bearer " + sentinel, []string{sentinel}, ""},
		{"notification authorization kv", "authorization=" + sentinel, []string{sentinel}, ""},
		{"notification api key kv", "api_key: " + sentinel, []string{sentinel}, ""},
		{"notification api key quoted", `{"apiKey": "` + sentinel + `"}`, []string{sentinel}, ""},
		{"notification token kv", "token=" + sentinel, []string{sentinel}, ""},
		{"notification password kv", "password: " + sentinel, []string{sentinel}, ""},
		{"notification dsn", "postgres://user:" + sentinel + "@db.example.com:5432/app", []string{sentinel}, ""},
		{"notification google key", "key AIza" + strings.Repeat("A", 35), []string{"AIza" + strings.Repeat("A", 35)}, ""},
		// The code review's subset probes (CS1 pass 1 review, subset.log).
		{"review camelCase token", "accessToken=abcd1234efgh5678", []string{"abcd1234efgh5678"}, ""},
		{"review quoted value with spaces", `{"password": "correct horse battery"}`, []string{"horse battery"}, ""},
		{"review escaped JSON", `{\"password\":\"hunter2hunter2\"}`, []string{"hunter2hunter2"}, ""},
		{"review hf_", "key hf_abcdefghijklmnopqrstuvwxyz12345678 end", []string{"hf_abcdefghij"}, ""},
		{"review ya29.", "tok ya29.abcdefghijklmnopqrstuvwxyz0123 end", []string{"ya29.abcdefghij"}, ""},
		{"review generic sk-", "tok sk-abcdefghijklmnopqrstuvwxyz0123456789 end", []string{"sk-abcdefghij"}, ""},
		{"review subscription_key", "subscription_key=abcd1234efgh5678", []string{"abcd1234efgh5678"}, ""},
		{"review code_verifier", "code_verifier=abcd1234efgh5678", []string{"abcd1234efgh5678"}, ""},
		// The shapes the brief names beyond those: reKVLong, Kilo, xAI,
		// Together, api_org_, AQ.Ab, Ollama and Unicode folding.
		{"kvlong bare key", "key: Zq8vLm2nPx4w", []string{"Zq8vLm2nPx4w"}, "key: "},
		{"kilo token", "endpoint https://kilo.example.com:8443/v1:AbCdEf0123456789xyz", []string{"AbCdEf0123456789xyz"}, "https://kilo.example.com:8443/v1:"},
		{"xai", "k xai-" + strings.Repeat("Ab12", 20) + " end", []string{strings.Repeat("Ab12", 20)}, ""},
		{"together tgp_v1_", "k tgp_v1_" + strings.Repeat("a", 43) + " end", []string{strings.Repeat("a", 43)}, ""},
		{"hf api_org_", "k api_org_" + strings.Repeat("Ab", 17) + " end", []string{strings.Repeat("Ab", 17)}, ""},
		{"gemini AQ.Ab", "k AQ.Ab" + strings.Repeat("x", 30) + " end", []string{strings.Repeat("x", 30)}, ""},
		{"ollama key", "ollama rejected 0123456789abcdef0123456789abcdef.AbCdEfGhIjKlMnOpQrStUvWx", []string{"0123456789abcdef0123456789abcdef"}, ""},
		{"kelvin-sign key folding", "api_\u212aey=abcd1234efgh5678", []string{"abcd1234efgh5678"}, ""},
		{"long-s password folding", "pa\u017f\u017fword=abcd1234efgh5678", []string{"abcd1234efgh5678"}, ""},
	}
}

func TestInternalRedactProbes(t *testing.T) {
	p := redact.Default()
	for _, c := range internalProbes() {
		out, _ := p.String(c.in)
		for _, s := range c.secrets {
			if strings.Contains(out, s) {
				t.Errorf("FAIL %s: String(%q) = %q; %q is not redacted", c.name, c.in, out, s)
			}
		}
		if !strings.Contains(out, redact.Marker) {
			t.Errorf("FAIL %s: String(%q) = %q, no marker", c.name, c.in, out)
		}
		if c.keep != "" && !strings.Contains(out, c.keep) {
			t.Errorf("FAIL %s: String(%q) = %q; %q not kept", c.name, c.in, out, c.keep)
		}
	}
}

// TestInternalRedactKeeps is internal/redact's no-over-redaction set: benign
// identifiers and diagnostics are returned unchanged.
func TestInternalRedactKeeps(t *testing.T) {
	p := redact.Default()
	for _, keep := range []string{
		"value secret_id here", "value token_v2 here", "value next_secret_in_line here", "value key_map here",
		`{"code":"context_length_exceeded"}`, `'code': 'model_not_found'`, "token: 128000",
		"connecting with the database and finishing up",
		"level=INFO msg=request completed server=ddg-search latency_ms=42",
		"Invalid bearer token", "Basic authentication is not supported",
		"tok sk-learn-tutorial-for-beginners end", "error code: 1102", "code=INVALID_TOKEN",
	} {
		if out, changed := p.String(keep); changed || out != keep {
			t.Errorf("FAIL keep %q: String = %q; a diagnostic must be kept", keep, out)
		}
	}
}

// TestInternalRedactSizeCap is internal/redact's 256 KiB bound: an oversized
// string is truncated with a marker before the passes run.
func TestInternalRedactSizeCap(t *testing.T) {
	in := strings.Repeat("a", 256*1024+5000)
	out, changed := redact.Default().String(in)
	if !changed || len(out) >= len(in) || !strings.Contains(out, "truncated 5000 bytes") {
		t.Errorf("FAIL size cap: len %d (input %d), changed %v, tail %q", len(out), len(in), changed, out[max(0, len(out)-40):])
	}
	// A secret past the bound is cut, never kept.
	tail := in + " ghp_abcdefghijklmnopqrstuvwxyz0123"
	if out, _ := redact.Default().String(tail); strings.Contains(out, "ghp_abcdefghij") {
		t.Errorf("FAIL size cap: a secret past the bound survived")
	}
}

// TestInternalRedactSlogRecord is internal/redact's slog-shaped line.
func TestInternalRedactSlogRecord(t *testing.T) {
	const sentinel = "SENTINEL-SLOG-77aa11"
	r := slog.NewRecord(time.Now(), slog.LevelInfo, "provider call failed", 0)
	r.AddAttrs(slog.String("authorization", "Bearer "+sentinel))
	var sb strings.Builder
	sb.WriteString(r.Message)
	r.Attrs(func(a slog.Attr) bool {
		sb.WriteString(" " + a.Key + "=" + a.Value.String())
		return true
	})
	if got, _ := redact.Default().String(sb.String()); strings.Contains(got, sentinel) {
		t.Errorf("FAIL slog-shaped line leaked the sentinel: %q", got)
	}
}

// plantedRand is the seeded source of TestInternalRedactPlantedSecrets.
type plantedRand struct{ *rand.Rand }

// word is n random characters from alphabet.
func (r plantedRand) word(n int, alphabet string) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = alphabet[r.IntN(len(alphabet))]
	}
	return string(b)
}

const (
	alnum     = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"
	base64url = alnum + "-_"
)

// value is a random secret value: never a number, never a snake_case word.
func (r plantedRand) value() string { return "v" + r.word(12+r.IntN(20), alnum) + "Z9" }

// TestInternalRedactPlantedSecrets is internal/redact's 1,000 seeded cases,
// each planting one secret of every class in a random JSON, form, header or
// prose context. No secret survives, through String or Bounded.
func TestInternalRedactPlantedSecrets(t *testing.T) {
	r := plantedRand{rand.New(rand.NewPCG(1, 2))}
	googleKey := func() string { return "AIza" + r.word(35, base64url) }
	standalone := map[string]func() string{
		"openai":    func() string { return "sk-" + r.word(24, base64url) },
		"anthropic": func() string { return "sk-ant-api03-" + r.word(24, base64url) },
		"xai":       func() string { return "xai-" + r.word(24, base64url) },
		"together":  func() string { return "tgp_v1_" + r.word(24, base64url) },
		"hf":        func() string { return "hf_" + r.word(24, alnum) },
		"google":    googleKey,
		"github":    func() string { return "ghp_" + r.word(30, alnum) },
		"jwt": func() string {
			return "eyJ" + r.word(16, base64url) + "." + r.word(20, base64url) + "." + r.word(20, base64url)
		},
	}
	keyed := []string{"password", "secret", "api_key", "apiKey", "client_secret", "clientSecret", "access_token",
		"refresh_token", "accessToken", "refreshToken", "idToken", "sessionToken", "signature", "private_key", "privateKey"}
	contexts := []func(key, value string) string{
		func(key, value string) string { return fmt.Sprintf(`{"model":"m","%s":"%s","n":3}`, key, value) },
		func(key, value string) string { return fmt.Sprintf("a=1&%s=%s&b=2", key, value) },
		func(key, value string) string { return fmt.Sprintf("X-Trace: 1\r\n%s: %s\r\n", key, value) },
		func(key, value string) string { return fmt.Sprintf("the request had %s=%s and failed", key, value) },
	}
	note := []func(secret string) string{
		func(secret string) string { return fmt.Sprintf(`{"message":"bad credential %s given"}`, secret) },
		func(secret string) string { return "a=1&note=" + secret + "&b=2" },
		func(secret string) string { return "X-Note: " + secret + "\r\n" },
		func(secret string) string { return "the key " + secret + " was refused" },
	}
	p := redact.Default()
	failed := 0
	for i := range 1000 {
		var b strings.Builder
		var secrets []string
		for _, class := range []string{"openai", "anthropic", "xai", "together", "hf", "google", "github", "jwt"} {
			secret := standalone[class]()
			secrets = append(secrets, secret)
			b.WriteString(note[r.IntN(len(note))](secret) + "\n")
		}
		for _, key := range keyed {
			secret := r.value()
			secrets = append(secrets, secret)
			b.WriteString(contexts[r.IntN(len(contexts))](key, secret) + "\n")
		}
		bearer, c1, c2 := r.value(), r.value(), r.value()
		pem := r.word(48, alnum)
		secrets = append(secrets, bearer, c1, c2, pem)
		b.WriteString("Authorization: Bearer " + bearer + "\n")
		b.WriteString("Cookie: s=" + c1 + "; t=" + c2 + "\n")
		b.WriteString(pemBlock(pem) + "\n")
		out, _ := p.String(b.String())
		bounded, _ := p.Bounded(b.String())
		for _, secret := range secrets {
			if (strings.Contains(out, secret) || strings.Contains(bounded, secret)) && failed < 20 {
				failed++
				t.Errorf("FAIL planted case %d: %q survived", i, secret)
			}
		}
	}
}
