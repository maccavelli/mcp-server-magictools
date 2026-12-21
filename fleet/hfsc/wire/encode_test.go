package wire

import (
	"fmt"
	"reflect"
	"testing"
)

// validFixture decodes the named valid fixture into a fresh message.
func validFixture(tb testing.TB, typ, name string) Message {
	tb.Helper()
	for _, fx := range readFixtures(tb, "valid") {
		if fx.typ == typ && fx.name == name {
			m := newMessage(typ)
			if err := Decode(fx.data, m); err != nil {
				tb.Fatalf("%s.%s: %v", typ, name, err)
			}
			return m
		}
	}
	tb.Fatalf("no valid fixture %s.%s", typ, name)
	return nil
}

// shapeDescriptor sets the optional collections and strings of d from the
// counts and strings given (a count of 4 or more leaves the member nil).
func shapeDescriptor(d *WireDescriptor, nExports, nAnn uint8, codec, charset, derived string) {
	d.Exports, d.Annotations = nil, nil
	if nExports < 4 {
		d.Exports = make([]string, nExports)
		for i := range d.Exports {
			d.Exports[i] = "text"
		}
	}
	if nAnn < 4 {
		d.Annotations = make(map[string]string, nAnn)
		for i := range nAnn {
			d.Annotations[fmt.Sprintf("io.github.maccavelli/k%d", i)] = "v"
		}
	}
	d.Codec, d.Charset, d.DerivedFrom = codec, charset, derived
}

// TestEncodeEmptyOptionalIsAbsent: a non-nil empty optional collection is
// encoded as absent, never as a present empty member, so Decode accepts the
// output and reads the absent form.
func TestEncodeEmptyOptionalIsAbsent(t *testing.T) {
	build := map[string]func(empty bool) Message{
		"WireDescriptor": func(empty bool) Message {
			d := validFixture(t, "WireDescriptor", "min").(*WireDescriptor)
			if empty {
				d.Exports, d.Annotations = []string{}, map[string]string{}
			}
			return d
		},
		"StatResult": func(empty bool) Message {
			r := validFixture(t, "StatResult", "min").(*StatResult)
			if empty {
				r.Descriptor.Exports, r.Descriptor.Annotations = []string{}, map[string]string{}
			}
			return r
		},
		"CommitResult": func(empty bool) Message {
			r := validFixture(t, "CommitResult", "min").(*CommitResult)
			if empty {
				r.Receipt.Descriptor.Exports, r.Receipt.Descriptor.Annotations = []string{}, map[string]string{}
			}
			return r
		},
	}
	for name, mk := range build {
		t.Run(name, func(t *testing.T) {
			out, err := Encode(mk(true))
			if err != nil {
				t.Fatalf("Encode: %v", err)
			}
			got := newMessage(name)
			if err := Decode(out, got); err != nil {
				t.Fatalf("Decode(Encode) = %v for %s", err, out)
			}
			if want := mk(false); !reflect.DeepEqual(got, want) {
				t.Fatalf("decoded %+v, want the absent form %+v", got, want)
			}
		})
	}
}

// FuzzWireEncode builds DTO values (not only Decode-accepted bytes): whenever
// Encode accepts a value, Decode must accept the output.
func FuzzWireEncode(f *testing.F) {
	f.Add(uint8(0), uint8(0), "", "", "")
	f.Add(uint8(1), uint8(1), "png", "utf-8", "")
	f.Add(uint8(9), uint8(9), "", "", "")
	f.Add(uint8(0), uint8(2), "x", "", "")
	f.Fuzz(func(t *testing.T, nExports, nAnn uint8, codec, charset, derived string) {
		d := validFixture(t, "WireDescriptor", "min").(*WireDescriptor)
		shapeDescriptor(d, nExports, nAnn, codec, charset, derived)
		stat := &StatResult{Descriptor: *d}
		com := validFixture(t, "CommitResult", "min").(*CommitResult)
		shapeDescriptor(&com.Receipt.Descriptor, nExports, nAnn, codec, charset, derived)
		for _, m := range []Message{d, stat, com} {
			out, err := Encode(m)
			if err != nil {
				continue // a value Encode refuses is not emitted
			}
			if err := Decode(out, newMessage(reflect.TypeOf(m).Elem().Name())); err != nil {
				t.Fatalf("%T: Decode(Encode) = %v for %s", m, err, out)
			}
		}
	})
}
