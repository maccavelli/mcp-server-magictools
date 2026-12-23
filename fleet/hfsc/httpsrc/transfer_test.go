package httpsrc

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc"
)

func isTimeout(err error) bool {
	var ne net.Error
	return errors.As(err, &ne) && ne.Timeout()
}

// TestFetchTimeouts (row N12): New sets the record's four bounds; with the
// seam at 50 ms each, a TLS handshake, headers and a body that stall each
// fail at their bound, and a body that keeps making progress for longer than
// every bound completes.
func TestFetchTimeouts(t *testing.T) {
	want := timeouts{dial: 10 * time.Second, tls: 10 * time.Second, headers: 30 * time.Second, noProgress: 30 * time.Second}
	if got := mustNew(t, Options{}).timeouts; got != want {
		t.Errorf("New's timeouts = %+v; want %+v", got, want)
	}
	const bound = 50 * time.Millisecond
	// allowance is scheduling slack on a loaded host: a stall must fail after
	// its bound and before 2*bound+allowance (500 ms), far below the next
	// bound that could end it (the test's own 10 s wait).
	const allowance = 400 * time.Millisecond
	hold := make(chan struct{})
	part := bigPNG(t, 1024)
	srv := startServer(t, false, func(w http.ResponseWriter, r *http.Request) {
		fl := w.(http.Flusher)
		switch r.URL.Path {
		case "/headers":
			holdUntil(hold, r)
		case "/body":
			w.Header().Set("Content-Type", "image/png")
			w.Header().Set("Content-Length", "4096")
			w.Write(part)
			fl.Flush()
			holdUntil(hold, r)
		case "/slow":
			w.Header().Set("Content-Type", "image/png")
			fl.Flush()
			for range 10 {
				time.Sleep(30 * time.Millisecond)
				w.Write([]byte{'a'})
				fl.Flush()
			}
		}
	})
	stall := startRaw(t, true)
	t.Cleanup(func() { close(hold) })
	f := testFetcher(t, Options{}, srv.port, stall.port)
	f.timeouts = timeouts{dial: bound, tls: bound, headers: bound, noProgress: bound}
	for _, leg := range []struct {
		name, url string
		is        func(error) bool
	}{
		{"tls handshake", fmt.Sprintf("https://127.0.0.1:%d/x.png", stall.port), isTimeout},
		{"headers", srv.url("127.0.0.1", "/headers"), isTimeout},
		{"body", srv.url("127.0.0.1", "/body"), func(err error) bool { return errors.Is(err, ErrStalled) }},
	} {
		start := time.Now()
		_, _, err := fetch(t, f, leg.url, hfsc.ClassImage)
		el := time.Since(start)
		if err == nil || !leg.is(err) {
			t.Errorf("%s stall: err = %v; want its timeout", leg.name, err)
		}
		if el < bound || el > 2*bound+allowance {
			t.Errorf("%s stall failed after %v; want between %v and %v", leg.name, el, bound, 2*bound+allowance)
		}
	}
	body, _, err := fetch(t, f, srv.url("127.0.0.1", "/slow"), hfsc.ClassImage)
	if err != nil || string(body) != "aaaaaaaaaa" {
		t.Errorf("a body making progress every 30 ms for 300 ms: err = %v, %q; want all 10 bytes", err, body)
	}
}

// TestStallTimerPausedWhileUnread (row G59): the no-progress bound runs only
// while a read waits on the network; a caller that stops reading for longer
// than the bound, then reads again, gets the whole body.
func TestStallTimerPausedWhileUnread(t *testing.T) {
	const bound = 50 * time.Millisecond
	payload := bigPNG(t, 64<<10)
	srv := startServer(t, false, serve("image/png", payload))
	f := testFetcher(t, Options{}, srv.port)
	f.timeouts = timeouts{dial: time.Second, tls: time.Second, headers: time.Second, noProgress: bound}
	ctx, cancel := context.WithTimeout(context.Background(), testWait)
	defer cancel()
	resp, err := f.Open(ctx, srv.url("127.0.0.1", "/x.png"), hfsc.ClassImage)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer resp.Body.Close()
	first := make([]byte, 1024)
	if _, err := io.ReadFull(resp.Body, first); err != nil {
		t.Fatalf("the first read: %v", err)
	}
	time.Sleep(5 * bound)
	rest, err := io.ReadAll(resp.Body)
	if err != nil || !bytes.Equal(bytes.Join([][]byte{first, rest}, nil), payload) {
		t.Fatalf("after the caller paused %v (the bound is %v): err = %v, %d of %d bytes; want the whole body",
			5*bound, bound, err, len(first)+len(rest), len(payload))
	}
}

// TestPolicyBounds (row G55): a MaxSize of math.MaxInt64 fetches normally;
// New refuses a policy whose MaxSize or Deadline is zero or less.
func TestPolicyBounds(t *testing.T) {
	img := pngBytes(t)
	srv := startServer(t, false, serve("image/png", img))
	f := testFetcher(t, Options{Policies: imagePolicy(math.MaxInt64)}, srv.port)
	if body, _, err := fetch(t, f, srv.url("127.0.0.1", "/x.png"), hfsc.ClassImage); err != nil || !bytes.Equal(body, img) {
		t.Errorf("MaxSize math.MaxInt64: err = %v, %d bytes; want the image", err, len(body))
	}
	for _, c := range []struct {
		name string
		mod  func(*hfsc.Policy)
	}{
		{"MaxSize 0", func(p *hfsc.Policy) { p.MaxSize = 0 }},
		{"MaxSize -1", func(p *hfsc.Policy) { p.MaxSize = -1 }},
		{"Deadline 0", func(p *hfsc.Policy) { p.Deadline = 0 }},
		{"Deadline -1", func(p *hfsc.Policy) { p.Deadline = -1 }},
	} {
		p := imagePolicy(1024)[0]
		c.mod(&p)
		g, err := New(Options{Policies: []hfsc.Policy{p}})
		if !errors.Is(err, hfsc.ErrInvalid) || g != nil {
			t.Errorf("%s: New = %v, %v; want hfsc.ErrInvalid and no Fetcher", c.name, g, err)
		}
	}
}

// TestContentLengthOverMax (row N13): a Content-Length over MaxSize is
// refused at Open with no body byte read; MaxSize exactly is accepted; a
// chunked body of MaxSize+1 aborts at that byte.
func TestContentLengthOverMax(t *testing.T) {
	const maxSize = 2048
	hold := make(chan struct{})
	exact, over := bigPNG(t, maxSize), bigPNG(t, maxSize+1)
	srv := startServer(t, false, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		switch r.URL.Path {
		case "/over":
			// Headers only: a fetcher that read a body byte would wait here.
			w.Header().Set("Content-Length", fmt.Sprint(maxSize+1))
			w.WriteHeader(http.StatusOK)
			w.(http.Flusher).Flush()
			holdUntil(hold, r)
		case "/exact":
			w.Write(exact)
		case "/chunked":
			w.(http.Flusher).Flush()
			w.Write(over)
		}
	})
	t.Cleanup(func() { close(hold) })
	f := testFetcher(t, Options{Policies: imagePolicy(maxSize)}, srv.port)
	if _, resp, err := fetch(t, f, srv.url("127.0.0.1", "/over"), hfsc.ClassImage); !errors.Is(err, hfsc.ErrTooLarge) || resp != nil {
		t.Errorf("Content-Length MaxSize+1: err = %v; want hfsc.ErrTooLarge and no Response", err)
	}
	if body, _, err := fetch(t, f, srv.url("127.0.0.1", "/exact"), hfsc.ClassImage); err != nil || len(body) != maxSize {
		t.Errorf("Content-Length MaxSize: err = %v, %d bytes; want all %d", err, len(body), maxSize)
	}
	body, _, err := fetch(t, f, srv.url("127.0.0.1", "/chunked"), hfsc.ClassImage)
	if !errors.Is(err, hfsc.ErrTooLarge) || len(body) != maxSize {
		t.Errorf("chunked MaxSize+1: err = %v after %d bytes; want hfsc.ErrTooLarge after exactly %d", err, len(body), maxSize)
	}
}

// TestContentEncodingRefused (row N14): every request asks for identity; a
// gzip, br or "gzip, identity" response is refused at Open; none and identity
// are accepted.
func TestContentEncodingRefused(t *testing.T) {
	img := pngBytes(t)
	var gz bytes.Buffer
	zw := gzip.NewWriter(&gz)
	zw.Write(img)
	zw.Close()
	var (
		mu  sync.Mutex
		aes []string
	)
	srv := startServer(t, false, func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		aes = append(aes, r.Header.Get("Accept-Encoding"))
		mu.Unlock()
		w.Header().Set("Content-Type", "image/png")
		switch r.URL.Path {
		case "/gzip":
			w.Header().Set("Content-Encoding", "gzip")
			w.Write(gz.Bytes())
		case "/br":
			w.Header().Set("Content-Encoding", "br")
			w.Write(img)
		case "/gzip-identity":
			w.Header().Set("Content-Encoding", "gzip, identity")
			w.Write(gz.Bytes())
		case "/identity":
			w.Header().Set("Content-Encoding", "identity")
			w.Write(img)
		default:
			w.Write(img)
		}
	})
	f := testFetcher(t, Options{}, srv.port)
	for _, p := range []string{"/gzip", "/br", "/gzip-identity"} {
		if _, resp, err := fetch(t, f, srv.url("127.0.0.1", p), hfsc.ClassImage); err == nil || resp != nil {
			t.Errorf("%s: err = %v; want a refusal and no Response", p, err)
		}
	}
	for _, p := range []string{"/none", "/identity"} {
		if body, _, err := fetch(t, f, srv.url("127.0.0.1", p), hfsc.ClassImage); err != nil || !bytes.Equal(body, img) {
			t.Errorf("%s: err = %v; want the image", p, err)
		}
	}
	mu.Lock()
	defer mu.Unlock()
	for i, ae := range aes {
		if ae != "identity" {
			t.Errorf("request %d sent Accept-Encoding %q; want identity", i, ae)
		}
	}
}

// TestTLSVerificationAlwaysOn (row N15): an untrusted or misnamed certificate
// and a TLS 1.1 server are refused before any request; a certificate trusted
// through the rootCAs seam is reached.
func TestTLSVerificationAlwaysOn(t *testing.T) {
	img := pngBytes(t)
	srv := startServer(t, true, serve("image/png", img))
	f := testFetcher(t, Options{}, srv.port)
	if _, _, err := fetch(t, f, srv.url("127.0.0.1", "/x.png"), hfsc.ClassImage); err == nil {
		t.Error("untrusted certificate: err = nil; want a refusal")
	}
	f.rootCAs = srv.pool()
	if _, _, err := fetch(t, f, srv.url("wrong.test", "/x.png"), hfsc.ClassImage); err == nil {
		t.Error("certificate for another name: err = nil; want a refusal")
	}
	if n := srv.reqs.Load(); n != 0 {
		t.Errorf("refused handshakes still sent %d requests; want 0", n)
	}
	if body, _, err := fetch(t, f, srv.url("127.0.0.1", "/x.png"), hfsc.ClassImage); err != nil || !bytes.Equal(body, img) {
		t.Errorf("trusted certificate: err = %v; want the image", err)
	}
	old := startServerWith(t, nil, true, &tls.Config{MinVersion: tls.VersionTLS10, MaxVersion: tls.VersionTLS11}, serve("image/png", img))
	g := testFetcher(t, Options{}, old.port)
	g.rootCAs = old.pool()
	if _, _, err := fetch(t, g, old.url("127.0.0.1", "/x.png"), hfsc.ClassImage); err == nil {
		t.Error("a TLS 1.1 server: err = nil; want a refusal")
	}
	if n := old.reqs.Load(); n != 0 {
		t.Errorf("the TLS 1.1 server received %d requests; want 0", n)
	}
}

// TestMisdeclaredMediaTypeRefused (row N18): an image or video fetch whose
// response declares application/octet-stream, or no type, is refused with
// hfsc.ErrMediaType although the body is valid; binary accepts octet-stream.
func TestMisdeclaredMediaTypeRefused(t *testing.T) {
	img, vid := pngBytes(t), mp4Bytes()
	srv := startServer(t, false, func(w http.ResponseWriter, r *http.Request) {
		body := img
		if strings.HasPrefix(r.URL.Path, "/video") {
			body = vid
		}
		ct := ""
		if strings.HasSuffix(r.URL.Path, "/octet") {
			ct = "application/octet-stream"
		}
		serve(ct, body)(w, r)
	})
	f := testFetcher(t, Options{}, srv.port)
	for _, c := range []struct {
		path  string
		class hfsc.MediaClass
	}{
		{"/image/octet", hfsc.ClassImage}, {"/image/none", hfsc.ClassImage},
		{"/video/octet", hfsc.ClassVideo}, {"/video/none", hfsc.ClassVideo},
	} {
		if _, resp, err := fetch(t, f, srv.url("127.0.0.1", c.path), c.class); !errors.Is(err, hfsc.ErrMediaType) || resp != nil {
			t.Errorf("%s as %s: err = %v; want hfsc.ErrMediaType and no Response", c.path, c.class, err)
		}
	}
	body, resp, err := fetch(t, f, srv.url("127.0.0.1", "/binary/octet"), hfsc.ClassBinary)
	if err != nil || !bytes.Equal(body, img) || resp.MediaType != "application/octet-stream" {
		t.Errorf("binary with octet-stream: err = %v; want the bytes as application/octet-stream", err)
	}
}

const watchPage = "<!DOCTYPE html><html><head><title>watch</title></head><body><video src=x></video></body></html>"

// TestWatchPageNotMedia (row N6): an HTML page fails with hfsc.ErrNotMedia,
// whether it declares text/html or sniffs as HTML, binary class included.
func TestWatchPageNotMedia(t *testing.T) {
	srv := startServer(t, false, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/declared":
			serve("text/html; charset=utf-8", []byte("plain words, not markup"))(w, r)
		case "/sniffed":
			serve("application/octet-stream", []byte(watchPage))(w, r)
		default:
			serve("image/png", []byte(watchPage))(w, r)
		}
	})
	f := testFetcher(t, Options{}, srv.port)
	for _, c := range []struct {
		path  string
		class hfsc.MediaClass
	}{
		{"/declared", hfsc.ClassBinary}, {"/declared", hfsc.ClassImage},
		{"/sniffed", hfsc.ClassBinary}, {"/as-image", hfsc.ClassImage},
	} {
		if _, resp, err := fetch(t, f, srv.url("127.0.0.1", c.path), c.class); !errors.Is(err, hfsc.ErrNotMedia) || resp != nil {
			t.Errorf("%s as %s: err = %v; want hfsc.ErrNotMedia and no Response", c.path, c.class, err)
		}
	}
}

// TestVideoDirectMediaOnly (row P7): a direct video URL is fetched; a watch
// page fails with hfsc.ErrNotMedia.
func TestVideoDirectMediaOnly(t *testing.T) {
	vid := mp4Bytes()
	srv := startServer(t, false, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/watch" {
			serve("text/html; charset=utf-8", []byte(watchPage))(w, r)
			return
		}
		serve("video/mp4", vid)(w, r)
	})
	f := testFetcher(t, Options{}, srv.port)
	body, resp, err := fetch(t, f, srv.url("127.0.0.1", "/clip.mp4"), hfsc.ClassVideo)
	if err != nil || !bytes.Equal(body, vid) || resp.MediaType != "video/mp4" {
		t.Errorf("direct video: err = %v; want the video as video/mp4", err)
	}
	if _, resp, err := fetch(t, f, srv.url("127.0.0.1", "/watch?v=x"), hfsc.ClassVideo); !errors.Is(err, hfsc.ErrNotMedia) || resp != nil {
		t.Errorf("watch page: err = %v; want hfsc.ErrNotMedia and no Response", err)
	}
}

// TestFetchedNameSanitized (row G47): the name comes from
// Content-Disposition, else the URL path's last segment percent-decoded, and
// is always NameFromOrigin's result, never the raw name.
func TestFetchedNameSanitized(t *testing.T) {
	cases := []struct{ name, path, cd, raw string }{
		{"dot-dot and NUL", "/a.png", "attachment; filename*=UTF-8''..%2F..%2Fev%00il.png", "../../ev\x00il.png"},
		{"NFD", "/b.png", "attachment; filename*=UTF-8''e%CC%81t%C3%A9.png", "e\u0301t\u00e9.png"},
		{"300 bytes", "/c.png", `attachment; filename="` + strings.Repeat("n", 296) + `.png"`, strings.Repeat("n", 296) + ".png"},
		{"encoded dot-dot path", "/dir/%2e%2e%2fx.png", "", "../x.png"},
	}
	img := pngBytes(t)
	cds := map[string]string{}
	for _, c := range cases {
		cds[c.path] = c.cd
	}
	srv := startServer(t, false, func(w http.ResponseWriter, r *http.Request) {
		if cd := cds[r.URL.EscapedPath()]; cd != "" {
			w.Header().Set("Content-Disposition", cd)
		}
		serve("image/png", img)(w, r)
	})
	f := testFetcher(t, Options{}, srv.port)
	for _, c := range cases {
		want := hfsc.NameFromOrigin(c.raw, hfsc.ClassImage, "image/png")
		if want == c.raw {
			t.Fatalf("%s: NameFromOrigin left the raw name unchanged; the case proves nothing", c.name)
		}
		_, resp, err := fetch(t, f, srv.url("127.0.0.1", c.path), hfsc.ClassImage)
		if err != nil {
			t.Errorf("%s: %v", c.name, err)
			continue
		}
		if resp.Name != want {
			t.Errorf("%s: Name = %q; want NameFromOrigin's %q", c.name, resp.Name, want)
		}
	}
}
