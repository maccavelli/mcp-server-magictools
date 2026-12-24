package collect

import (
	"context"
	"log/slog"
	"strings"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/redact"
)

// levelTrace is slog's trace level as CSSA maps it (row L11).
const levelTrace = slog.Level(-8)

// tap is the collector's frame tap (row A9, as 0044 A5): at trace level each
// frame in and out is logged after redaction, never before. Redaction is a
// scrub by value of every secret in the credential table, then the fleet
// policy, so a secret a frame quotes is gone before the text is formatted.
type tap struct {
	log     *slog.Logger
	policy  *redact.Policy
	secrets func() []string
}

func newTap(log *slog.Logger, secrets func() []string) *tap {
	return &tap{log: log, policy: redact.Default(), secrets: secrets}
}

// redacted is the frame's text with the policy applied and every known
// secret replaced.
func (t *tap) redacted(body []byte) string {
	s := string(body)
	for _, sec := range t.secrets() {
		if sec != "" {
			s = strings.ReplaceAll(s, sec, redact.Marker)
		}
	}
	out, _ := t.policy.String(s)
	return out
}

// frame logs one frame at trace level, redacted first.
func (t *tap) frame(dir, session string, body []byte) {
	if !t.log.Enabled(context.Background(), levelTrace) {
		return
	}
	text := t.redacted(body)
	t.log.Log(context.Background(), levelTrace, "cssa collect frame", "dir", dir, "session", session, "frame", text)
}
