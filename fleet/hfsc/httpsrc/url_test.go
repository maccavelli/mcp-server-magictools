package httpsrc

import (
	"bytes"
	"errors"
	"fmt"
	"net/http"
	"net/netip"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc"
)

// TestURLRules (row N9): each refused URL fails Open with hfsc.ErrInvalid
// before any lookup or dial; a listed port and a 4 KiB URL are reached; a
// response whose headers exceed 64 KiB fails with no Response.
func TestURLRules(t *testing.T) {
	img := pngBytes(t)
	srv := startServer(t, false, serve("image/png", img))
	other := startServer(t, false, serve("image/png", img))
	var lookups, dials atomic.Int64
	f := mustNew(t, Options{Ports: []uint16{srv.port}})
	f.lookup = fixedLookup(nil, &lookups)
	f.dialGuard = func(ap netip.AddrPort) bool {
		dials.Add(1)
		return loopbackOnly(ap)
	}
	base := srv.url("media.test", "/")
	refused := []struct{ name, url string }{
		{"file scheme", "file:///etc/passwd"},
		{"ftp scheme", "ftp://media.test/x.png"},
		{"data scheme", "data:image/png;base64,iVBORw0KGgo="},
		{"userinfo user", fmt.Sprintf("http://user@media.test:%d/x.png", srv.port)},
		{"userinfo user and password", fmt.Sprintf("http://user:pass@media.test:%d/x.png", srv.port)},
		{"unlisted port", other.url("media.test", "/x.png")},
		{"over 4 KiB", base + strings.Repeat("a", 4096-len(base)+1)},
		{"no host", "http:///x.png"},
	}
	for _, c := range refused {
		lookups.Store(0)
		dials.Store(0)
		_, _, err := fetch(t, f, c.url, hfsc.ClassImage)
		if !errors.Is(err, hfsc.ErrInvalid) {
			t.Errorf("%s: err = %v; want hfsc.ErrInvalid", c.name, err)
		}
		if l, d := lookups.Load(), dials.Load(); l != 0 || d != 0 {
			t.Errorf("%s: %d lookups and %d dials; want 0 and 0", c.name, l, d)
		}
	}
	if n, m := srv.reqs.Load(), other.conns.Load(); n != 0 || m != 0 {
		t.Errorf("refused URLs reached the servers: %d requests, %d connections; want 0", n, m)
	}
	for _, c := range []struct{ name, url string }{
		{"listed port", srv.url("media.test", "/x.png")},
		{"exactly 4 KiB", base + strings.Repeat("a", 4096-len(base))},
	} {
		lookups.Store(0)
		body, _, err := fetch(t, f, c.url, hfsc.ClassImage)
		if err != nil || !bytes.Equal(body, img) {
			t.Errorf("%s: err = %v, %d bytes; want the image", c.name, err, len(body))
		}
		if lookups.Load() != 1 {
			t.Errorf("%s: %d lookups; want 1", c.name, lookups.Load())
		}
	}
	big := startServer(t, false, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("X-Big", strings.Repeat("b", 70<<10))
		w.Header().Set("Content-Type", "image/png")
		w.Write(img)
	})
	if _, resp, err := fetch(t, testFetcher(t, Options{}, big.port), big.url("127.0.0.1", "/x.png"), hfsc.ClassImage); err == nil || resp != nil {
		t.Errorf("headers over 64 KiB: err = %v, Response %v; want an error and no Response", err, resp != nil)
	}
}

// TestRedirectPolicy (row N2): five redirects are followed and a sixth is
// refused; an https to http redirect is refused before the http target is
// reached; http to https is followed.
func TestRedirectPolicy(t *testing.T) {
	img := pngBytes(t)
	var final atomic.Int64
	chain := startServer(t, false, func(w http.ResponseWriter, r *http.Request) {
		n, _ := strconv.Atoi(strings.TrimPrefix(r.URL.Path, "/r/"))
		if n == 0 {
			final.Add(1)
			serve("image/png", img)(w, r)
			return
		}
		http.Redirect(w, r, fmt.Sprintf("/r/%d", n-1), http.StatusFound)
	})
	f := testFetcher(t, Options{}, chain.port)
	if body, _, err := fetch(t, f, chain.url("media.test", "/r/5"), hfsc.ClassImage); err != nil || !bytes.Equal(body, img) {
		t.Errorf("five redirects: err = %v; want the image", err)
	}
	final.Store(0)
	if _, _, err := fetch(t, f, chain.url("media.test", "/r/6"), hfsc.ClassImage); err == nil {
		t.Error("six redirects: err = nil; want a refusal")
	}
	if final.Load() != 0 {
		t.Error("six redirects: the final target was reached")
	}

	plain := startServer(t, false, serve("image/png", img))
	down := startServer(t, true, func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, plain.url("127.0.0.1", "/x.png"), http.StatusFound)
	})
	g := testFetcher(t, Options{}, plain.port, down.port)
	g.rootCAs = down.pool()
	if _, _, err := fetch(t, g, down.url("127.0.0.1", "/x.png"), hfsc.ClassImage); err == nil {
		t.Error("https to http: err = nil; want a refusal")
	}
	if c, r := plain.conns.Load(), plain.reqs.Load(); c != 0 || r != 0 {
		t.Errorf("https to http: the http target saw %d connections, %d requests; want 0", c, r)
	}

	secure := startServer(t, true, serve("image/png", img))
	up := startServer(t, false, func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, secure.url("127.0.0.1", "/x.png"), http.StatusFound)
	})
	h := testFetcher(t, Options{}, secure.port, up.port)
	h.rootCAs = secure.pool()
	if body, _, err := fetch(t, h, up.url("127.0.0.1", "/x.png"), hfsc.ClassImage); err != nil || !bytes.Equal(body, img) {
		t.Errorf("http to https: err = %v; want the image", err)
	}
}

// TestRedirectTargetsRevalidated (row N10): a redirect to a target N9 refuses
// fails with hfsc.ErrInvalid, and one to a name or literal that is a refused
// address fails at the dial; no target is reached.
func TestRedirectTargetsRevalidated(t *testing.T) {
	img := pngBytes(t)
	b := startServer(t, false, serve("image/png", img)) // listed, exempt
	c := startServer(t, false, serve("image/png", img)) // unlisted, exempt
	d := startServer(t, false, serve("image/png", img)) // listed, not exempt
	locs := map[string]string{
		"/file":     "file:///etc/passwd",
		"/ftp":      "ftp://media.test/x.png",
		"/data":     "data:image/png;base64,iVBORw0KGgo=",
		"/userinfo": fmt.Sprintf("http://user:pass@media.test:%d/x.png", b.port),
		"/port":     c.url("media.test", "/x.png"),
		"/name":     fmt.Sprintf("http://private.test:%d/x.png", d.port),
		"/literal":  d.url("127.0.0.1", "/x.png"),
	}
	a := startServer(t, false, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Location", locs[r.URL.Path])
		w.WriteHeader(http.StatusFound)
	})
	f := mustNew(t, Options{Ports: []uint16{a.port, b.port, d.port}})
	f.lookup = fixedLookup(map[string][]netip.Addr{"private.test": {netip.MustParseAddr("127.0.0.1")}}, nil)
	exempt := map[uint16]bool{a.port: true, b.port: true, c.port: true}
	f.dialGuard = func(ap netip.AddrPort) bool { return loopbackOnly(ap) && exempt[ap.Port()] }
	for _, p := range []string{"/file", "/ftp", "/data", "/userinfo", "/port"} {
		if _, _, err := fetch(t, f, a.url("127.0.0.1", p), hfsc.ClassImage); !errors.Is(err, hfsc.ErrInvalid) {
			t.Errorf("redirect %s: err = %v; want hfsc.ErrInvalid", p, err)
		}
	}
	for _, p := range []string{"/name", "/literal"} {
		if _, _, err := fetch(t, f, a.url("127.0.0.1", p), hfsc.ClassImage); !errors.Is(err, ErrBlocked) {
			t.Errorf("redirect %s: err = %v; want ErrBlocked", p, err)
		}
	}
	for name, s := range map[string]*server{"userinfo target": b, "unlisted-port target": c, "refused-address target": d} {
		if n := s.conns.Load(); n != 0 {
			t.Errorf("the %s saw %d connections; want 0", name, n)
		}
	}
}

// TestNoProxyNoCookies (row N11): the proxy variables are ignored, and a
// cookie set by a redirect is never sent.
func TestNoProxyNoCookies(t *testing.T) {
	proxy := startRaw(t, false)
	purl := fmt.Sprintf("http://127.0.0.1:%d", proxy.port)
	for _, k := range []string{"HTTP_PROXY", "HTTPS_PROXY", "ALL_PROXY", "http_proxy", "https_proxy", "all_proxy"} {
		t.Setenv(k, purl)
	}
	t.Setenv("NO_PROXY", "")
	t.Setenv("no_proxy", "")
	img := pngBytes(t)
	var (
		mu      sync.Mutex
		cookies []string
	)
	srv := startServer(t, false, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/set" {
			http.SetCookie(w, &http.Cookie{Name: "sid", Value: "secret", Path: "/"})
			http.Redirect(w, r, "/final", http.StatusFound)
			return
		}
		mu.Lock()
		cookies = append(cookies, r.Header.Values("Cookie")...)
		mu.Unlock()
		serve("image/png", img)(w, r)
	})
	secure := startServer(t, true, serve("image/png", img))
	f := testFetcher(t, Options{}, srv.port, secure.port, proxy.port)
	f.rootCAs = secure.pool()
	if body, _, err := fetch(t, f, srv.url("media.test", "/set"), hfsc.ClassImage); err != nil || !bytes.Equal(body, img) {
		t.Errorf("http fetch: err = %v; want the image", err)
	}
	if body, _, err := fetch(t, f, secure.url("example.com", "/x.png"), hfsc.ClassImage); err != nil || !bytes.Equal(body, img) {
		t.Errorf("https fetch: err = %v; want the image", err)
	}
	if n := proxy.conns.Load(); n != 0 {
		t.Errorf("the proxy saw %d connections; want 0", n)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(cookies) != 0 {
		t.Errorf("the redirect target received Cookie %q; want none", cookies)
	}
}
