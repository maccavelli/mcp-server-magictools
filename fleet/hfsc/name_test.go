package hfsc

import (
	"context"
	"errors"
	"strings"
	"testing"
)

// TestNameSanitized (rows X10 and G1): origin-derived names are reduced to
// their final segment, NFC-normalized and sanitized per Appendix A.1;
// host-supplied names are checked, NFC included, and refused, never
// rewritten.
func TestNameSanitized(t *testing.T) {
	origin := []struct{ raw, mediaType, want string }{
		{"https://h.test/dir/sub/photo.png", "image/png", "photo.png"},
		{`C:\Users\x\report.pdf`, "application/pdf", "report.pdf"},
		{"CON", "text/plain", "_CON"},
		{"lpt1.txt", "text/plain", "_lpt1.txt"},
		{"a\x00b\x1fc\u0085d.txt", "text/plain", "a_b_c_d.txt"},
		{"file.txt:stream", "text/plain", "file.txt_stream"},
		{"..", "image/png", "image.png"},
		{"dir/", "video/mp4", "video.mp4"},
		{"", "application/json", "json.json"},
		{"e\u0301.png", "image/png", "\u00e9.png"},
		{strings.Repeat("\u00e9", 200), "text/plain", strings.Repeat("\u00e9", 127)},
	}
	for _, c := range origin {
		class, _ := classOfType(DefaultPolicies(), c.mediaType)
		if got := nameFromOrigin(c.raw, class, c.mediaType); got != c.want {
			t.Errorf("nameFromOrigin(%q) = %q, want %q", c.raw, got, c.want)
		}
	}
	refused := []string{
		"", ".", "..", "a/b", `a\b`, "a:b", "nul\x00", "tab\tname", "c1\u0085", "CON", "con.txt", "COM1", "Lpt9.log",
		strings.Repeat("x", 256), "e\u0301.png", string([]byte{0xff, 0xfe}),
	}
	for _, name := range refused {
		if err := checkName(name); err == nil {
			t.Errorf("checkName(%q) accepted", name)
		}
	}
	for _, name := range []string{"report.pdf", "\u00e9.png", strings.Repeat("x", 255), "CONFIG.txt"} {
		if err := checkName(name); err != nil {
			t.Errorf("checkName(%q) = %v", name, err)
		}
	}
	s, _ := newTestStore(t, nil)
	spec := textSpec(t)
	spec.Name = "e\u0301.txt"
	if u, err := s.Create(context.Background(), spec); err == nil {
		u.Close()
		t.Error("Create accepted a host-supplied NFD name")
	} else if !errors.Is(err, errInvalid) {
		t.Errorf("NFD refusal = %v, want errInvalid", err)
	}
	spec = textSpec(t)
	spec.Name = "\u00e9.txt"
	r := ingest(t, s, []byte("x"), spec)
	if r.Publication.Descriptor.Name != "\u00e9.txt" {
		t.Errorf("an NFC host name was rewritten to %q", r.Publication.Descriptor.Name)
	}
}
