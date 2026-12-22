package remote

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc"
	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc/broker"
)

// listen serves store on the real local endpoint of this OS (a Unix socket,
// or its temp fallback; a named pipe on Windows) and returns its address.
func listen(t *testing.T, store *hfsc.Store) (*broker.Server, string) {
	t.Helper()
	bound := make(chan string, 1)
	srv := broker.New(store, broker.Options{Namespace: "hfsc-test", OnListen: func(ep string) { bound <- ep }})
	served := make(chan error, 1)
	go func() { served <- srv.ListenAndServe(context.Background()) }()
	t.Cleanup(func() {
		_ = srv.Close()
		if err := <-served; !errors.Is(err, broker.ErrServerClosed) {
			t.Errorf("ListenAndServe: %v", err)
		}
	})
	select {
	case ep := <-bound:
		return srv, ep
	case err := <-served:
		t.Fatalf("ListenAndServe: %v", err)
	case <-time.After(10 * time.Second):
		t.Fatal("ListenAndServe did not bind")
	}
	return nil, ""
}

// TestSpoolFallbackBeforeFirstByte (row T13, native on each host; row G20):
// a producer that cannot open the spool path the broker hands it reports so
// before any byte (abort, reason cancelled), begins again under the same
// operation key with jsonrpc, and commits there; the spool file is removed.
// A producer that can open it delivers through it.
func TestSpoolFallbackBeforeFirstByte(t *testing.T) {
	if runtime.GOOS != "windows" {
		tmp, err := os.MkdirTemp("/tmp", "t13")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.RemoveAll(tmp) })
		t.Setenv("TMPDIR", tmp)
	}
	ctx := context.Background()
	store := newStore(t)
	srv, endpoint := listen(t, store)
	grant := mint(t, srv)
	c, err := Dial(ctx, endpoint, grant)
	if err != nil {
		t.Fatalf("Dial %s: %v", endpoint, err)
	}
	defer c.Close()
	if !c.spoolNegotiated() {
		t.Fatal("spool was not negotiated over the local endpoint")
	}

	var handed []string
	c.openSpool = func(path string) (*os.File, error) {
		handed = append(handed, path)
		return nil, &fs.PathError{Op: "open", Path: filepath.Base(path), Err: fs.ErrPermission}
	}
	body := data(300_000, 5)
	sp := spec("video/mp4", int64(len(body)))
	r, err := c.Ingest(ctx, bytes.NewReader(body), sp)
	if err != nil {
		t.Fatalf("Ingest with an unusable spool path: %v", err)
	}
	if len(handed) != 1 {
		t.Fatalf("%d spool paths handed to the producer, want 1", len(handed))
	}
	if _, err := os.Lstat(handed[0]); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the aborted spool file is still there: %v", err)
	}
	st, err := c.Status(ctx, sp.OperationKey)
	if err != nil {
		t.Fatalf("Status of the original operation key: %v", err)
	}
	if st.State != hfsc.StateCommitted || st.Receipt == nil || st.Receipt.Publication.ID != r.Publication.ID {
		t.Fatalf("the original operation key resolves to %+v, want the fallback's commit", st)
	}
	if got := readBack(t, c, r.Publication.ID); !bytes.Equal(got, body) {
		t.Fatalf("read back %d bytes, want the %d produced", len(got), len(body))
	}

	c.openSpool = func(path string) (*os.File, error) {
		handed = append(handed, path)
		return os.OpenFile(path, os.O_WRONLY, 0)
	}
	through := data(200_000, 9)
	sp2 := spec("video/mp4", int64(len(through)))
	r2, err := c.Ingest(ctx, bytes.NewReader(through), sp2)
	if err != nil {
		t.Fatalf("Ingest through the spool file: %v", err)
	}
	if len(handed) != 2 {
		t.Fatalf("%d spool paths handed, want 2", len(handed))
	}
	if _, err := os.Lstat(handed[1]); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the committed spool file is still there: %v", err)
	}
	if got := readBack(t, c, r2.Publication.ID); !bytes.Equal(got, through) {
		t.Fatalf("read back %d bytes through spool, want %d", len(got), len(through))
	}
	if u := store.Usage(); u.Uploads != 0 || u.Staging != 0 {
		t.Fatalf("usage %+v after both commits, want no upload and no staging", u)
	}
}
