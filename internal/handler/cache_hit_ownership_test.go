package handler

import "testing"

// TestCacheHitDoesNotMutateCachedEntry pins the cache-hit clone.
// A minified miss fills the cache, a second minified call is a rendered hit,
// and a third call with bypass is a hit that must return the raw downstream
// result. The stored entry keeps that raw Content and StructuredContent and
// gains no Meta key that post-processing adds.
func TestCacheHitDoesNotMutateCachedEntry(t *testing.T) {
	f := newPhase2Fixture(t, phase2Schema(false), phase2ResultFactory())
	args := map[string]any{"query": "two results"}
	raw, text := phase2RawResult()

	first := f.phase2Call(t, args, false)
	if first.StructuredContent != nil {
		t.Fatal("minified miss was not rendered")
	}
	second := f.phase2Call(t, args, false)
	if second.StructuredContent != nil {
		t.Fatal("minified hit was not rendered")
	}
	third := f.phase2Call(t, args, true)
	phase2AssertRaw(t, third, raw, text)
	if got := f.calls.Load(); got != 1 {
		t.Fatalf("downstream calls=%d, want one cache fill", got)
	}

	stored, ok := f.h.Responses.Get(f.h.getCacheKey(phase2URN, args))
	if !ok {
		t.Fatal("cached entry missing")
	}
	phase2AssertRaw(t, stored, raw, text)
	if _, present := stored.Meta["bypass_minification"]; present {
		t.Fatalf("cached entry carries bypass_minification: %#v", stored.Meta)
	}
	if _, present := stored.Meta["_diagnostics"]; present {
		t.Fatalf("cached entry carries _diagnostics: %#v", stored.Meta)
	}
	for key := range stored.Meta {
		t.Errorf("cached entry carries Meta key %q that post-processing adds: %#v", key, stored.Meta)
	}
}
