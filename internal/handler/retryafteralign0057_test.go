package handler

// 0057 Phase 3, pass 9 (row N1; owner ruling 2026-12-30, "Same cap for all embeds (Recommended)"): an align_tools
// call whose query embed is asked to wait above the cap returns without waiting, with the result it gives on any other
// provider error.

import (
	"net/http"
	"regexp"
	"testing"
	"testing/synctest"
	"time"
)

// correlationID is the one part of a result that differs between any two calls.
var correlationID = regexp.MustCompile(`"proxy_correlation_id": "[0-9a-f-]+"`)

func TestAlignQueryRetryAfterAboveCap(t *testing.T) {
	call := func(t *testing.T, status int) (text string, took time.Duration, failed bool) {
		t.Helper()
		f := &embedFake{status: status, retryAfter: "3600"}
		h := newStopHandler(t, f)
		synctest.Test(t, func(t *testing.T) {
			start := time.Now()
			res := align(t, h, map[string]any{"query": "read the long file contents"}, nil)
			text, took, failed = correlationID.ReplaceAllString(resultText(res), ""), time.Since(start), res.IsError
		})
		if f.calls.Load() == 0 {
			t.Fatal("FAIL [N1] the align call made no embed request")
		}
		return text, took, failed
	}
	var want, got string
	var wantFailed, gotFailed bool
	t.Run("another provider error", func(t *testing.T) {
		want, _, wantFailed = call(t, http.StatusBadRequest)
	})
	t.Run("a long Retry-After", func(t *testing.T) {
		var took time.Duration
		got, took, gotFailed = call(t, http.StatusTooManyRequests)
		if took != 0 {
			t.Errorf("FAIL [N1] the align call took %v on the provider's Retry-After, want no wait", took)
		}
	})
	if got != want || gotFailed != wantFailed || want == "" {
		t.Errorf("FAIL [N1] the result differs from that of another provider error:\n%s\n---\n%s", got, want)
	}
}
