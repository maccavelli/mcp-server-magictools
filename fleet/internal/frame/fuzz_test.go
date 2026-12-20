package frame

import (
	"bytes"
	"testing"
)

func FuzzFrameDecode(f *testing.F) {
	f.Add([]byte{0, 0, 0, 0})
	f.Add([]byte{0, 0, 0, 1, '{'})
	f.Fuzz(func(t *testing.T, data []byte) {
		codec, err := New(HFSCCeilings())
		if err != nil {
			t.Fatal(err)
		}
		_, _ = codec.Read(bytes.NewReader(data))
	})
}
