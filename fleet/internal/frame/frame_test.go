package frame

import (
	"bytes"
	"errors"
	"io"
	"runtime"
	"testing"
)

type counting struct {
	r    io.Reader
	read int
}

func (c *counting) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	c.read += n
	return n, err
}

func TestFrameCeilingBeforeAlloc(t *testing.T) {
	codec, err := New(Ceilings{PreAuth: 16, Authed: 32})
	if err != nil {
		t.Fatal(err)
	}
	var prefix [4]byte
	prefix[3] = 20 // 20 > 16
	body := bytes.Repeat([]byte{0xab}, 20)
	raw := append(prefix[:], body...)
	got := &counting{r: bytes.NewReader(raw)}
	_, err = codec.Read(got)
	if !errors.Is(err, ErrCeiling) {
		t.Fatalf("Read err = %v, want ErrCeiling", err)
	}
	if got.read != 4 {
		t.Fatalf("body bytes consumed: read %d, want 4", got.read)
	}

	// Allocation on its own (W3, review finding I3): a prefix far above the
	// ceiling is refused before the body buffer exists. Each Read sees a
	// 1 MiB length against HFSC's 4 KiB pre-auth ceiling and no body bytes,
	// so a body-sized allocation before the check would add 1 MiB per Read.
	hfsc, err := New(HFSCCeilings())
	if err != nil {
		t.Fatal(err)
	}
	const reads = 64
	const prefixLen = 1 << 20
	var big [4]byte
	big[1] = prefixLen >> 16 // 0x00100000 = 1 MiB
	readers := make([]*bytes.Reader, reads)
	for i := range readers {
		readers[i] = bytes.NewReader(big[:])
	}
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	for _, r := range readers {
		if _, err := hfsc.Read(r); !errors.Is(err, ErrCeiling) {
			t.Fatalf("Read of a 1 MiB prefix: err = %v, want ErrCeiling", err)
		}
	}
	runtime.ReadMemStats(&after)
	if grew := after.TotalAlloc - before.TotalAlloc; grew >= prefixLen {
		t.Fatalf("%d refused frames allocated %d bytes; a body buffer was allocated before the ceiling check", reads, grew)
	}
}

func TestListenerSettingsIndependent(t *testing.T) {
	first, err := New(Ceilings{PreAuth: 4096, Authed: 8192})
	if err != nil {
		t.Fatal(err)
	}
	second, err := New(Ceilings{PreAuth: 1024, Authed: 2048})
	if err != nil {
		t.Fatal(err)
	}
	body := bytes.Repeat([]byte{1}, 2000)
	var buf bytes.Buffer
	if err := first.Write(&buf, body); err != nil {
		t.Fatalf("first listener lost its ceiling: %v", err)
	}
	if _, err := first.Read(&buf); err != nil {
		t.Fatalf("first listener lost its ceiling: %v", err)
	}
	if second.Ceilings().PreAuth != 1024 || first.Ceilings().PreAuth != 4096 {
		t.Fatalf("ceilings aliased: first %d second %d", first.Ceilings().PreAuth, second.Ceilings().PreAuth)
	}
}

func TestHFSCCeilings(t *testing.T) {
	c := HFSCCeilings()
	if c.PreAuth != HFSCPreAuth || c.Authed != HFSCAuthed {
		t.Fatalf("HFSC ceilings = %+v", c)
	}
}
