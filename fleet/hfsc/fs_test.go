package hfsc

import (
	"bytes"
	"errors"
	"io/fs"
	"strconv"
	"testing"
	"testing/fstest"
)

// TestStoreFS runs fstest.TestFS over Store.FS() on a frozen store (section 4,
// "FS()"; the PLAN's Confirmation note).
func TestStoreFS(t *testing.T) {
	s, _ := newTestStore(t, func(e *storeEnv) { e.opts.PartSize = 64 << 10 })
	var names []string
	for i := 0; i < 3; i++ {
		data := bytes.Repeat([]byte(strconv.Itoa(i)), 70_000*i+1)
		r := ingest(t, s, data, textSpec(t))
		names = append(names, string(r.Publication.ID))
	}
	if err := fstest.TestFS(s.FS(), names...); err != nil {
		t.Fatal(err)
	}
	if _, err := s.FS().Open("0123456789abcdef0123456789abcdef"); !errorsIsNotExist(err) {
		t.Errorf("unknown name = %v, want fs.ErrNotExist", err)
	}
}

func errorsIsNotExist(err error) bool {
	var pe *fs.PathError
	return errors.As(err, &pe) && errors.Is(pe.Err, fs.ErrNotExist)
}
