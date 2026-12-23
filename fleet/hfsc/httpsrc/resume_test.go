package httpsrc

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"testing"

	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc"
)

// dropAfter answers 200 with a Content-Length of total and the given headers,
// writes part, and closes the connection: a mid-body failure.
func dropAfter(w http.ResponseWriter, status string, hdr http.Header, total int, part []byte) {
	conn, rw, err := w.(http.Hijacker).Hijack()
	if err != nil {
		return
	}
	defer conn.Close()
	fmt.Fprintf(rw, "HTTP/1.1 %s\r\nContent-Length: %d\r\nConnection: close\r\n", status, total)
	for k, vs := range hdr {
		for _, v := range vs {
			fmt.Fprintf(rw, "%s: %s\r\n", k, v)
		}
	}
	rw.WriteString("\r\n")
	rw.Write(part)
	rw.Flush()
}

// partial answers 206 with Content-Range bytes start-(start+len(body)-1)/complete.
func partial(w http.ResponseWriter, start, complete int, body []byte) {
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, start+len(body)-1, complete))
	w.Header().Set("Content-Length", fmt.Sprint(len(body)))
	w.WriteHeader(http.StatusPartialContent)
	w.Write(body)
}

// resumeCase serves payload as a 200 that fails after cut bytes, with etag,
// and answers a Range request with answer.
type resumeCase struct {
	srv    *server
	mu     sync.Mutex
	ranges []string
}

func newResumeCase(t *testing.T, payload []byte, cut int, etag string, answer func(http.ResponseWriter, *http.Request)) *resumeCase {
	t.Helper()
	rc := &resumeCase{}
	rc.srv = startServer(t, false, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Range") == "" {
			dropAfter(w, "200 OK", http.Header{"Etag": {etag}, "Content-Type": {"image/png"}}, len(payload), payload[:cut])
			return
		}
		rc.mu.Lock()
		rc.ranges = append(rc.ranges, r.Header.Get("Range")+" if-range "+r.Header.Get("If-Range"))
		rc.mu.Unlock()
		answer(w, r)
	})
	return rc
}

// TestResumeRules (row N4): one resume, with a strong ETag only, through
// Range and If-Range; a 206 whose Content-Range does not start at the offset
// or changes the complete length aborts with nothing appended; a 200 to the
// Range request fails the read with ErrRestart, and the upload it fed leaves
// nothing in the store.
func TestResumeRules(t *testing.T) {
	const n, cut = 4000, 1000
	payload := bigPNG(t, n)
	rest := payload[cut:]
	strong := `"v1"`

	ok := newResumeCase(t, payload, cut, strong, func(w http.ResponseWriter, _ *http.Request) { partial(w, cut, n, rest) })
	body, _, err := fetch(t, testFetcher(t, Options{}, ok.srv.port), ok.srv.url("127.0.0.1", "/x.png"), hfsc.ClassImage)
	if err != nil || !bytes.Equal(body, payload) {
		t.Errorf("strong ETag: err = %v, %d bytes; want the whole payload", err, len(body))
	}
	ok.mu.Lock()
	if want := fmt.Sprintf("bytes=%d- if-range %s", cut, strong); len(ok.ranges) != 1 || ok.ranges[0] != want {
		t.Errorf("strong ETag: resume requests %q; want [%q]", ok.ranges, want)
	}
	ok.mu.Unlock()

	for _, c := range []struct {
		name, etag string
		reqs       int64
		answer     func(http.ResponseWriter, *http.Request)
	}{
		{"weak ETag", `W/"v1"`, 1, func(w http.ResponseWriter, _ *http.Request) { partial(w, cut, n, rest) }},
		{"no ETag", "", 1, func(w http.ResponseWriter, _ *http.Request) { partial(w, cut, n, rest) }},
		{"Content-Range at another offset", strong, 2, func(w http.ResponseWriter, _ *http.Request) { partial(w, 0, n, payload) }},
		{"complete length changed", strong, 2, func(w http.ResponseWriter, _ *http.Request) {
			partial(w, cut, n+1, append(append([]byte(nil), rest...), 'x'))
		}},
		{"a second failure", strong, 2, func(w http.ResponseWriter, _ *http.Request) {
			dropAfter(w, "206 Partial Content", http.Header{"Content-Range": {fmt.Sprintf("bytes %d-%d/%d", cut, n-1, n)}}, len(rest), rest[:500])
		}},
	} {
		rc := newResumeCase(t, payload, cut, c.etag, c.answer)
		body, _, err := fetch(t, testFetcher(t, Options{}, rc.srv.port), rc.srv.url("127.0.0.1", "/x.png"), hfsc.ClassImage)
		if err == nil || errors.Is(err, ErrRestart) {
			t.Errorf("%s: err = %v; want an abort that is not ErrRestart", c.name, err)
		}
		if got := rc.srv.reqs.Load(); got != c.reqs {
			t.Errorf("%s: %d requests; want %d", c.name, got, c.reqs)
		}
		if c.name != "a second failure" && !bytes.Equal(body, payload[:cut]) {
			t.Errorf("%s: read %d bytes; want the %d-byte prefix and nothing appended", c.name, len(body), cut)
		}
	}

	restart := newResumeCase(t, payload, cut, strong, serve("image/png", payload))
	f := testFetcher(t, Options{}, restart.srv.port)
	ctx, cancel := context.WithTimeout(context.Background(), testWait)
	defer cancel()
	resp, err := f.Open(ctx, restart.srv.url("127.0.0.1", "/x.png"), hfsc.ClassImage)
	if err != nil {
		t.Fatalf("200 to the Range request: Open: %v", err)
	}
	st := newStore(t)
	if err := ingest(st, resp, hfsc.ClassImage); !errors.Is(err, ErrRestart) {
		t.Errorf("200 to the Range request: ingest err = %v; want one wrapping ErrRestart", err)
	}
	assertNothingLeft(t, st)
}

// TestReprDigestMismatch (row N3): the request asks for a sha-256
// Repr-Digest; a matching one passes; a mismatch fails the read at EOF with
// hfsc.ErrIntegrity, and the upload it fed leaves nothing in the store.
func TestReprDigestMismatch(t *testing.T) {
	payload := bigPNG(t, 3000)
	good := sha256.Sum256(payload)
	bad := sha256.Sum256([]byte("another object"))
	var (
		mu    sync.Mutex
		wants []string
	)
	srv := startServer(t, false, func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		wants = append(wants, r.Header.Get("Want-Repr-Digest"))
		mu.Unlock()
		sum := good
		if r.URL.Path == "/bad" {
			sum = bad
		}
		w.Header().Set("Repr-Digest", "sha-256=:"+base64.StdEncoding.EncodeToString(sum[:])+":")
		serve("image/png", payload)(w, r)
	})
	f := testFetcher(t, Options{}, srv.port)
	if body, _, err := fetch(t, f, srv.url("127.0.0.1", "/good"), hfsc.ClassImage); err != nil || !bytes.Equal(body, payload) {
		t.Errorf("matching Repr-Digest: err = %v; want the payload", err)
	}
	if _, _, err := fetch(t, f, srv.url("127.0.0.1", "/bad"), hfsc.ClassImage); !errors.Is(err, hfsc.ErrIntegrity) {
		t.Errorf("mismatched Repr-Digest: err = %v; want hfsc.ErrIntegrity", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), testWait)
	defer cancel()
	resp, err := f.Open(ctx, srv.url("127.0.0.1", "/bad"), hfsc.ClassImage)
	if err != nil {
		t.Fatalf("mismatched Repr-Digest: Open: %v", err)
	}
	st := newStore(t)
	if err := ingest(st, resp, hfsc.ClassImage); !errors.Is(err, hfsc.ErrIntegrity) {
		t.Errorf("mismatched Repr-Digest: ingest err = %v; want hfsc.ErrIntegrity", err)
	}
	assertNothingLeft(t, st)
	mu.Lock()
	defer mu.Unlock()
	for i, w := range wants {
		if w != "sha-256=10" {
			t.Errorf("request %d sent Want-Repr-Digest %q; want sha-256=10", i, w)
		}
	}
}
