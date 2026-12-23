package httpsrc

import (
	"bytes"
	"compress/gzip"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc"
)

// TestRefusalClasses (row G58): each exported refusal class is matched by
// errors.Is, by its own sentinel and by none of the other five, and its error
// carries no part of the URL (row N16).
func TestRefusalClasses(t *testing.T) {
	classes := map[string]error{
		"ErrBlocked": ErrBlocked, "ErrTLS": ErrTLS, "ErrStalled": ErrStalled,
		"ErrDowngrade": ErrDowngrade, "ErrEncoding": ErrEncoding, "ErrStatus": ErrStatus,
	}
	const q = "/canarypath/x.png?token=canaryquery"
	hold := make(chan struct{})
	payload := bigPNG(t, 3000)
	var gz bytes.Buffer
	zw := gzip.NewWriter(&gz)
	zw.Write(payload)
	zw.Close()
	plain := startServer(t, false, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Query().Get("c") {
		case "stall":
			w.Header().Set("Content-Type", "image/png")
			w.Header().Set("Content-Length", "4096")
			w.Write(payload[:1024])
			w.(http.Flusher).Flush()
			holdUntil(hold, r)
		case "gzip":
			w.Header().Set("Content-Type", "image/png")
			w.Header().Set("Content-Encoding", "gzip")
			w.Write(gz.Bytes())
		case "missing":
			http.NotFound(w, r)
		default:
			serve("image/png", payload)(w, r)
		}
	})
	secure := startServer(t, true, func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, plain.url("canaryhost.test", q), http.StatusFound)
	})
	t.Cleanup(func() { close(hold) })
	f := testFetcher(t, Options{}, plain.port, secure.port)
	guarded := testFetcher(t, Options{}, plain.port, secure.port)
	guarded.dialGuard = nil
	trusted := testFetcher(t, Options{}, plain.port, secure.port)
	trusted.rootCAs = secure.pool()
	fast := testFetcher(t, Options{}, plain.port, secure.port)
	fast.timeouts = timeouts{dial: time.Second, tls: time.Second, headers: time.Second, noProgress: 50 * time.Millisecond}
	for _, c := range []struct {
		class string
		f     *Fetcher
		url   string
	}{
		{"ErrBlocked", guarded, plain.url("canaryhost.test", q)},
		{"ErrTLS", f, secure.url("canaryhost.test", q)},
		{"ErrStalled", fast, plain.url("canaryhost.test", q+"&c=stall")},
		{"ErrDowngrade", trusted, secure.url("127.0.0.1", q)},
		{"ErrEncoding", f, plain.url("canaryhost.test", q+"&c=gzip")},
		{"ErrStatus", f, plain.url("canaryhost.test", q+"&c=missing")},
	} {
		_, _, err := fetch(t, c.f, c.url, hfsc.ClassImage)
		if !errors.Is(err, classes[c.class]) {
			t.Errorf("%s: err = %v; want errors.Is %s", c.class, err, c.class)
			continue
		}
		for name, other := range classes {
			if name != c.class && errors.Is(err, other) {
				t.Errorf("%s: err = %v is also %s", c.class, err, name)
			}
		}
		for _, canary := range []string{"canaryhost", "canarypath", "canaryquery"} {
			if strings.Contains(err.Error(), canary) {
				t.Errorf("%s: the error carries %q: %v", c.class, canary, err)
			}
		}
	}
}
