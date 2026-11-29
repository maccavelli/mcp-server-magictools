package redact

import (
	"log/slog"
	"strings"
	"testing"
	"time"
)

// TestNotificationRedaction_SDKPort pins the behavior MADR 0019's state table
// decides for the MCP log-notification path: the ported SDK engine redacts
// every secret class mcplib's engine redacted (a superset, never weaker), and
// RedactString is String under the mcplib spelling.
func TestNotificationRedaction_SDKPort(t *testing.T) {
	const sentinel = "SENTINEL-SECRET-9f3ab27c"
	cases := []struct {
		name string
		in   string
	}{
		{"bearer", "Authorization: Bearer " + sentinel},
		{"authorization kv", "authorization=" + sentinel},
		{"api key kv", "api_key: " + sentinel},
		{"api key quoted", `{"apiKey": "` + sentinel + `"}`},
		{"token kv", "token=" + sentinel},
		{"password kv", "password: " + sentinel},
		{"dsn", "postgres://user:" + sentinel + "@db.example.com:5432/app"},
		{"google key", "key AIza" + strings.Repeat("A", 35)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := RedactString(tc.in)
			if strings.Contains(got, sentinel) {
				t.Errorf("RedactString leaked the sentinel: %q", got)
			}
			if strings.Contains(got, "AIza"+strings.Repeat("A", 35)) {
				t.Errorf("RedactString leaked the Google key: %q", got)
			}
			if got != String(tc.in) {
				t.Errorf("RedactString and String disagree: %q vs %q", got, String(tc.in))
			}
		})
	}

	// Clean text passes through unchanged.
	clean := "level=INFO msg=request completed server=ddg-search latency_ms=42"
	if got := RedactString(clean); got != clean {
		t.Errorf("clean line changed: %q", got)
	}
}

// TestNotificationRedaction_SlogRecord exercises the shape internal/logging's
// renderData builds: message plus key=value attrs, redacted as one line.
func TestNotificationRedaction_SlogRecord(t *testing.T) {
	const sentinel = "SENTINEL-SLOG-77aa11"
	r := slog.NewRecord(time.Now(), slog.LevelInfo, "provider call failed", 0)
	r.AddAttrs(slog.String("authorization", "Bearer "+sentinel))
	var sb strings.Builder
	sb.WriteString(r.Message)
	r.Attrs(func(a slog.Attr) bool {
		sb.WriteString(" " + a.Key + "=" + a.Value.String())
		return true
	})
	if got := RedactString(sb.String()); strings.Contains(got, sentinel) {
		t.Errorf("slog-shaped line leaked the sentinel: %q", got)
	}
}

// TestRedactString_OversizedLine pins the SDK engine's 256 KiB bound: a line
// larger than the bound is truncated with a marker, not passed through whole.
func TestRedactString_OversizedLine(t *testing.T) {
	huge := strings.Repeat("x", 300*1024)
	got := RedactString(huge)
	if len(got) >= len(huge) {
		t.Errorf("oversized line was not truncated: len %d >= %d", len(got), len(huge))
	}
}
