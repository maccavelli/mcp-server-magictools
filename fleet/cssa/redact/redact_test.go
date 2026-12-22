package redact_test

import (
	"regexp"
	"strings"
	"testing"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/redact"
)

// Planted is one planted secret per pass (row L2): the text holding it, the
// secret itself, and the label that must survive.
type Planted struct {
	Rule, Text, Secret, Keep string
}

// PlantedSecrets has a case for every pass of the default policy.
var PlantedSecrets = []Planted{
	{"pem", "key:\n-----BEGIN RSA PRIVATE KEY-----\nMIIEowIBAAKCAQEAx9\nZm9vYmFy\n-----END RSA PRIVATE KEY-----\nafter", "MIIEowIBAAKCAQEAx9", "after"},
	{"auth", "Authorization: Bearer abcDEF123456789xyz", "abcDEF123456789xyz", "Authorization: "},
	{"cookie", "Cookie: session=s3cr3tvalue; theme=dark", "s3cr3tvalue", "Cookie: session="},
	{"kv", "db_password=hunter2hunter2 ok", "hunter2hunter2", "db_password="},
	{"kvlong", "error key=Zq8vLm2nPx4w end", "Zq8vLm2nPx4w", "key="},
	{"kilo", "https://kilo.example.com/api:AbCdEf0123456789xyz end", "AbCdEf0123456789xyz", "https://kilo.example.com/api:"},
	{"dsn", "postgres://admin:pa55word@db.local/x", "pa55word", "postgres://"},
	{"token", "tok ghp_abcdefghijklmnopqrstuvwxyz0123 end", "ghp_abcdefghijklmnopqrstuvwxyz0123", "end"},
	{"token-fallback", "tok sk-Abc123Def456Ghi789Jk end", "sk-Abc123Def456Ghi789Jk", "end"},
	{"ollama", "ollama key 0123456789abcdef0123456789abcdef.AbCdEfGhIjKlMnOpQrStUvWx end", "0123456789abcdef0123456789abcdef", "ollama key "},
}

func TestEveryPatternHasAPlantedCase(t *testing.T) {
	have := map[string]bool{}
	for _, c := range PlantedSecrets {
		have[c.Rule] = true
	}
	for _, name := range redact.Default().Rules() {
		if !have[name] {
			t.Errorf("FAIL pattern %q has no planted secret", name)
		}
	}
}

func TestPlantedSecretPerPattern(t *testing.T) {
	p := redact.Default()
	for _, c := range PlantedSecrets {
		out, changed := p.String(c.Text)
		if !changed || strings.Contains(out, c.Secret) || !strings.Contains(out, redact.Marker) || !strings.Contains(out, c.Keep) {
			t.Errorf("FAIL %s: String(%q) = %q, changed=%v", c.Rule, c.Text, out, changed)
		}
		b, changed := p.Bounded(c.Text)
		if !changed || strings.Contains(b, c.Secret) || len(b) > len(c.Text) {
			t.Errorf("FAIL %s: Bounded(%q) = %q", c.Rule, c.Text, b)
		}
	}
}

// tokenSamples is one secret per alternative of the token pass.
var tokenSamples = []string{
	"eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxIn0.c2lnbmF0dXJl",
	"sk-" + strings.Repeat("A1", 10) + "T3BlbkFJ" + strings.Repeat("b2", 10),
	"sk-proj-abcdefghijklmnopqrst",
	"sk-ant-api03-abcdefghijklmnopqrst",
	"sk-or-v1-" + strings.Repeat("0a", 32),
	"sk-" + strings.Repeat("Ab1", 21) + "Z",
	"xai-" + strings.Repeat("Ab12", 20),
	"tgp_v1_" + strings.Repeat("a", 43),
	"tgp_abcdefghijklmnop",
	"hf_" + strings.Repeat("Ab", 17),
	"hf_abcdefghijklmnopq",
	"api_org_" + strings.Repeat("Ab", 17),
	"AQ.Ab" + strings.Repeat("x", 30),
	"ya29.abcdefghijklmnopqrstuvwxyz0123",
	"1//0" + strings.Repeat("a", 40),
	"AKIAABCDEFGHIJKLMNOP",
	"ghp_abcdefghijklmnopqrstuvwxyz0123",
	"github_pat_0123456789abcdefghij",
	"xoxb-1234567890-abcdef",
	"sk_live_abcdefghijklmnop1234",
	"AIza" + "SyA1234567890abcdefghijklmnopqrstuv",
	"-----BEGIN PRIVATE KEY-----\nMIIB\n-----END PRIVATE KEY-----",
	"secret_abcdef123",
}

// TestEveryTokenAlternativeHasAPlantedCase checks that each alternative of
// the token pass matches one of tokenSamples, and that the default policy
// removes every sample.
func TestEveryTokenAlternativeHasAPlantedCase(t *testing.T) {
	for _, alt := range redact.TokenAlternativesForTest() {
		re := regexp.MustCompile(alt)
		found := false
		for _, s := range tokenSamples {
			if re.MatchString(s) {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("FAIL token alternative %q has no planted secret", alt)
		}
	}
	p := redact.Default()
	for _, s := range tokenSamples {
		if out, _ := p.String("x " + s + " y"); strings.Contains(out, s) {
			t.Errorf("FAIL token sample %q survived: %q", s, out)
		}
	}
}

func TestRedactPEMBody(t *testing.T) {
	in := "a\n-----BEGIN PRIVATE KEY-----\nMIIBVwIBADANBgkqhkiG9w0BAQEFAASC\nAT8wggE7AgEAAkEAq7BFUpkGp3+XQBBB\n-----END PRIVATE KEY-----\nz"
	out, _ := redact.Default().String(in)
	for _, part := range []string{"BEGIN PRIVATE KEY", "MIIBVwIBADANBgkqhkiG9w0BAQEFAASC", "AT8wggE7AgEAAkEAq7BFUpkGp3+XQBBB", "END PRIVATE KEY"} {
		if strings.Contains(out, part) {
			t.Errorf("PEM block part %q survived: %q", part, out)
		}
	}
	if out != "a\n"+redact.Marker+"\nz" {
		t.Errorf("String = %q, want the block replaced by one marker", out)
	}
	// No footer: the base64 body still goes.
	out, _ = redact.Default().String("-----BEGIN EC PRIVATE KEY-----\nMHcCAQEEIBb0\nAoGCCqGSM49")
	if strings.Contains(out, "MHcCAQEEIBb0") || strings.Contains(out, "AoGCCqGSM49") {
		t.Errorf("footerless body survived: %q", out)
	}
}

func TestDenyListMatching(t *testing.T) {
	p := redact.Default()
	for _, k := range []string{"token", "auth_token", "http.request.body", "request_body", "PASSWORD", "user.Secret", "query", "prompt", "cookie", "file.path"} {
		if !p.Denied(k) {
			t.Errorf("Denied(%q) = false, want true", k)
		}
	}
	for _, k := range []string{"tokens_used", "direction", "tool", "pathology", "token.count", "authtoken"} {
		if p.Denied(k) {
			t.Errorf("Denied(%q) = true, want false", k)
		}
	}
}

func TestBoundedNeverLengthens(t *testing.T) {
	p := redact.Default()
	// A match of 10 bytes or more becomes the marker.
	long := "xoxb-1234567890-abcdef"
	if out, _ := p.Bounded(long); out != redact.Marker {
		t.Errorf("Bounded(%q) = %q, want %q", long, out, redact.Marker)
	}
	// A shorter match becomes '*' repeated to its length.
	short := "pwd=abcd"
	out, changed := p.Bounded(short)
	if !changed || out != "pwd=****" {
		t.Errorf("Bounded(%q) = %q, want %q", short, out, "pwd=****")
	}
	if out, _ := p.String(short); out != "pwd="+redact.Marker {
		t.Errorf("String(%q) = %q, want the marker", short, out)
	}
	if p.Rewrites("ok") || !p.Rewrites(long) {
		t.Errorf("Rewrites disagrees with String")
	}
	// Over every probe of internal/redact's set, Bounded never lengthens.
	for _, c := range internalProbes() {
		if b, _ := p.Bounded(c.in); len(b) > len(c.in) {
			t.Errorf("FAIL %s: Bounded lengthened %d to %d bytes", c.name, len(c.in), len(b))
		}
	}
}
