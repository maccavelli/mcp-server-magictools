package httpsrc

import (
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc"
)

// TestErrorsAndLogsCarryNoURL (row N16): no refusal's error, in any format,
// and no log record carries a URL's userinfo, host, path or query, including
// a redirect target's query.
func TestErrorsAndLogsCarryNoURL(t *testing.T) {
	canaries := []string{"canaryuser", "canarypass", "canaryhost", "canarypath", "canaryquery", "canarysig", "canaryredirect"}
	const q = "/canarypath/x.png?token=canaryquery&X-Amz-Signature=canarysig&c="
	hold := make(chan struct{})
	payload := bigPNG(t, 3000)
	unlisted := startRaw(t, false)
	var gz bytes.Buffer
	zw := gzip.NewWriter(&gz)
	zw.Write(payload)
	zw.Close()
	plain := startServer(t, false, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Query().Get("c") {
		case "redirect-ftp":
			w.Header().Set("Location", "ftp://canaryhost.test/canarypath?sig=canaryredirect")
			w.WriteHeader(http.StatusFound)
		case "redirect-port":
			w.Header().Set("Location", fmt.Sprintf("http://canaryhost.test:%d/canarypath?sig=canaryredirect", unlisted.port))
			w.WriteHeader(http.StatusFound)
		case "redirect-escape":
			w.Header().Set("Location", "/canarypath%zz?token=canaryquery")
			w.WriteHeader(http.StatusFound)
		case "redirect-host":
			w.Header().Set("Location", "http://[canaryhost/p?token=canaryquery")
			w.WriteHeader(http.StatusFound)
		case "headers":
			holdUntil(hold, r)
		case "body":
			w.Header().Set("Content-Type", "image/png")
			w.Header().Set("Content-Length", "4096")
			w.Write(payload[:1024])
			w.(http.Flusher).Flush()
			holdUntil(hold, r)
		case "too-large":
			w.Header().Set("Content-Type", "image/png")
			w.Header().Set("Content-Length", "1048576")
			w.WriteHeader(http.StatusOK)
		case "gzip":
			w.Header().Set("Content-Type", "image/png")
			w.Header().Set("Content-Encoding", "gzip")
			w.Write(gz.Bytes())
		case "octet":
			serve("application/octet-stream", payload)(w, r)
		case "html":
			serve("text/html", []byte(watchPage))(w, r)
		case "restart":
			if r.Header.Get("Range") == "" {
				dropAfter(w, "200 OK", http.Header{"Etag": {`"v1"`}, "Content-Type": {"image/png"}}, len(payload), payload[:1000])
				return
			}
			serve("image/png", payload)(w, r)
		default:
			serve("image/png", payload)(w, r)
		}
	})
	secure := startServer(t, true, func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, plain.url("canaryhost.test", "/canarypath?sig=canaryredirect"), http.StatusFound)
	})
	t.Cleanup(func() { close(hold) })
	logs := &logStore{}
	opts := Options{Policies: imagePolicy(8192), Logger: slog.New(&capture{store: logs})}
	f := testFetcher(t, opts, plain.port, secure.port)
	fast := testFetcher(t, opts, plain.port, secure.port)
	fast.timeouts = timeouts{dial: time.Second, tls: time.Second, headers: 50 * time.Millisecond, noProgress: 50 * time.Millisecond}
	guarded := testFetcher(t, opts, plain.port, secure.port)
	guarded.dialGuard = nil
	trusted := testFetcher(t, opts, plain.port, secure.port)
	trusted.rootCAs = secure.pool()

	plainURL := func(c string) string { return plain.url("canaryhost.test", q+c) }
	secureURL := func(host string) string { return secure.url(host, q) }
	isAny := func(error) bool { return true }
	is := func(target error) func(error) bool { return func(err error) bool { return errors.Is(err, target) } }
	for _, sc := range []struct {
		name string
		f    *Fetcher
		url  string
		want func(error) bool
	}{
		{"N1 dial refused", guarded, plainURL("ok"), is(ErrBlocked)},
		{"N9 userinfo", f, fmt.Sprintf("http://canaryuser:canarypass@canaryhost.test:%d%sok", plain.port, q), is(hfsc.ErrInvalid)},
		{"N9 unlisted port", f, fmt.Sprintf("http://canaryhost.test:%d%sok", unlisted.port, q), is(hfsc.ErrInvalid)},
		{"N9 scheme", f, "ftp://canaryhost.test" + q, is(hfsc.ErrInvalid)},
		{"N9 unparsable", f, "http://canaryhost.test/canarypath%zz?token=canaryquery", is(hfsc.ErrInvalid)},
		{"N9 too long", f, plainURL(strings.Repeat("a", 4096)), is(hfsc.ErrInvalid)},
		{"N10 redirect scheme", f, plainURL("redirect-ftp"), is(hfsc.ErrInvalid)},
		{"N10 redirect port", f, plainURL("redirect-port"), is(hfsc.ErrInvalid)},
		{"N16 redirect Location, bad escape", f, plainURL("redirect-escape"), is(hfsc.ErrInvalid)},
		{"N16 redirect Location, bad host", f, plainURL("redirect-host"), is(hfsc.ErrInvalid)},
		{"N2 downgrade", trusted, secure.url("127.0.0.1", q), isAny},
		{"N12 headers", fast, plainURL("headers"), isTimeout},
		{"N12 body", fast, plainURL("body"), is(ErrStalled)},
		{"N13 too large", f, plainURL("too-large"), is(hfsc.ErrTooLarge)},
		{"N14 encoding", f, plainURL("gzip"), isAny},
		{"N15 untrusted", f, secureURL("canaryhost.test"), isAny},
		{"N15 wrong name", trusted, secureURL("canaryhost.test"), isAny},
		{"N18 media type", f, plainURL("octet"), is(hfsc.ErrMediaType)},
		{"not media", f, plainURL("html"), is(hfsc.ErrNotMedia)},
		{"restart", f, plainURL("restart"), is(ErrRestart)},
	} {
		_, _, err := fetch(t, sc.f, sc.url, hfsc.ClassImage)
		if err == nil || !sc.want(err) {
			t.Errorf("%s: err = %v; want its refusal", sc.name, err)
			continue
		}
		for _, text := range []string{err.Error(), fmt.Sprintf("%+v", err), fmt.Sprintf("%#v", err)} {
			for _, c := range canaries {
				if strings.Contains(text, c) {
					t.Errorf("%s: the error carries %q: %s", sc.name, c, text)
				}
			}
		}
	}
	lines := logs.all()
	if len(lines) == 0 {
		t.Fatal("no log record was written; the log check would prove nothing")
	}
	for _, line := range lines {
		for _, c := range canaries {
			if strings.Contains(line, c) {
				t.Errorf("a log record carries %q: %s", c, line)
			}
		}
	}
}
