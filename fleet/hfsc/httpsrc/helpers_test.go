package httpsrc

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"log"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc"
)

// testWait bounds every test fetch, so a broken rule fails its test rather
// than hanging it.
const testWait = 10 * time.Second

// opKey is a valid operation key (Appendix A.1).
const opKey = hfsc.OperationKey("0123456789abcdef0123456789abcdef")

// server is a loopback httptest server that counts the connections it
// accepts and the requests it serves.
type server struct {
	*httptest.Server
	port  uint16
	conns atomic.Int64
	reqs  atomic.Int64
}

func startServer(t *testing.T, useTLS bool, h http.HandlerFunc) *server {
	t.Helper()
	return startServerWith(t, nil, useTLS, nil, h)
}

// startServerWith starts a server on ln (nil: a 127.0.0.1 listener), with
// cfg as its TLS configuration when useTLS.
func startServerWith(t *testing.T, ln net.Listener, useTLS bool, cfg *tls.Config, h http.HandlerFunc) *server {
	t.Helper()
	s := &server{}
	s.Server = httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.reqs.Add(1)
		h(w, r)
	}))
	if ln != nil {
		s.Listener.Close()
		s.Listener = ln
	}
	s.Config.ConnState = func(_ net.Conn, st http.ConnState) {
		if st == http.StateNew {
			s.conns.Add(1)
		}
	}
	s.Config.ErrorLog = log.New(io.Discard, "", 0)
	if useTLS {
		s.TLS = cfg
		s.StartTLS()
	} else {
		s.Start()
	}
	t.Cleanup(s.Close)
	s.port = portOf(t, s.Listener.Addr())
	return s
}

// url is this server's URL under host, which a test lookup resolves.
func (s *server) url(host, pathAndQuery string) string {
	scheme := "http"
	if s.TLS != nil {
		scheme = "https"
	}
	return fmt.Sprintf("%s://%s%s", scheme, net.JoinHostPort(host, fmt.Sprint(s.port)), pathAndQuery)
}

// pool trusts this server's certificate, through the rootCAs seam only.
func (s *server) pool() *x509.CertPool {
	p := x509.NewCertPool()
	p.AddCert(s.Certificate())
	return p
}

func portOf(t *testing.T, a net.Addr) uint16 {
	t.Helper()
	ap, err := netip.ParseAddrPort(a.String())
	if err != nil {
		t.Fatal(err)
	}
	return ap.Port()
}

// rawListener accepts and counts TCP connections. hold keeps each open, with
// nothing written, until the test ends; otherwise each is closed at once.
type rawListener struct {
	port  uint16
	conns atomic.Int64
}

func startRaw(t *testing.T, hold bool) *rawListener {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	r := &rawListener{port: portOf(t, ln.Addr())}
	var (
		wg   sync.WaitGroup
		mu   sync.Mutex
		held []net.Conn
	)
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			r.conns.Add(1)
			if !hold {
				c.Close()
				continue
			}
			mu.Lock()
			held = append(held, c)
			mu.Unlock()
		}
	}()
	t.Cleanup(func() {
		ln.Close()
		wg.Wait()
		mu.Lock()
		for _, c := range held {
			c.Close()
		}
		mu.Unlock()
	})
	return r
}

// holdUntil blocks a handler until the test ends (hold closed) or the client
// goes away.
func holdUntil(hold <-chan struct{}, r *http.Request) {
	select {
	case <-hold:
	case <-r.Context().Done():
	}
}

// testNames are the only names a test lookup answers; no test asks DNS.
func fixedLookup(extra map[string][]netip.Addr, calls *atomic.Int64) func(context.Context, string) ([]netip.Addr, error) {
	return func(_ context.Context, host string) ([]netip.Addr, error) {
		if calls != nil {
			calls.Add(1)
		}
		if a, ok := extra[host]; ok {
			return a, nil
		}
		switch host {
		case "media.test", "example.com", "canaryhost.test", "wrong.test":
			return []netip.Addr{netip.MustParseAddr("127.0.0.1")}, nil
		}
		return nil, errors.New("test lookup: unknown name")
	}
}

// loopbackOnly is PLAN P4's dial-guard exemption: loopback test servers.
func loopbackOnly(ap netip.AddrPort) bool { return ap.Addr().Unmap().IsLoopback() }

// mustNew is New for options a test holds valid.
func mustNew(t testing.TB, opts Options) *Fetcher {
	t.Helper()
	f, err := New(opts)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return f
}

// testFetcher lists ports, answers names from fixedLookup, and exempts
// loopback from the dial guard.
func testFetcher(t testing.TB, opts Options, ports ...uint16) *Fetcher {
	t.Helper()
	opts.Ports = append(opts.Ports, ports...)
	f := mustNew(t, opts)
	f.lookup = fixedLookup(nil, nil)
	f.dialGuard = loopbackOnly
	return f
}

// fetch opens rawURL and reads the whole body. On an Open error it returns no
// Response; on a read error it returns the bytes read before it.
func fetch(t *testing.T, f *Fetcher, rawURL string, class hfsc.MediaClass) ([]byte, *Response, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), testWait)
	defer cancel()
	resp, err := f.Open(ctx, rawURL, class)
	if err != nil {
		if resp != nil {
			t.Errorf("Open returned a Response with its error %v", err)
		}
		return nil, nil, err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	return b, resp, err
}

func pngBytes(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.RGBA{R: 255, A: 255})
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// bigPNG is a PNG followed by padding: over the 512-byte sniff, so a body can
// fail after Open has returned.
func bigPNG(t *testing.T, n int) []byte {
	t.Helper()
	p := pngBytes(t)
	return append(p, bytes.Repeat([]byte{0xAB}, n-len(p))...)
}

func mp4Bytes() []byte {
	b := []byte("\x00\x00\x00\x18ftypmp42\x00\x00\x00\x00mp42isom")
	return append(b, bytes.Repeat([]byte{0}, 64)...)
}

// serve answers with contentType ("" sends no Content-Type at all) and body.
func serve(contentType string, body []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		if contentType == "" {
			w.Header()["Content-Type"] = nil
		} else {
			w.Header().Set("Content-Type", contentType)
		}
		w.Write(body)
	}
}

func imagePolicy(maxSize int64) []hfsc.Policy {
	for _, p := range hfsc.DefaultPolicies() {
		if p.Class == hfsc.ClassImage {
			p.MaxSize = maxSize
			return []hfsc.Policy{p}
		}
	}
	return nil
}

// logStore collects every record of a capture handler, as text.
type logStore struct {
	mu    sync.Mutex
	lines []string
}

func (l *logStore) all() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]string(nil), l.lines...)
}

type capture struct {
	store *logStore
	pre   string
}

func (c *capture) Enabled(context.Context, slog.Level) bool { return true }

func (c *capture) Handle(_ context.Context, r slog.Record) error {
	var b strings.Builder
	b.WriteString(c.pre + r.Message)
	r.Attrs(func(a slog.Attr) bool {
		fmt.Fprintf(&b, " %s=%v", a.Key, a.Value.Resolve())
		return true
	})
	c.store.mu.Lock()
	c.store.lines = append(c.store.lines, b.String())
	c.store.mu.Unlock()
	return nil
}

func (c *capture) WithAttrs(as []slog.Attr) slog.Handler {
	pre := c.pre
	for _, a := range as {
		pre += fmt.Sprintf("%s=%v ", a.Key, a.Value.Resolve())
	}
	return &capture{store: c.store, pre: pre}
}

func (c *capture) WithGroup(name string) slog.Handler {
	return &capture{store: c.store, pre: c.pre + name + "."}
}

// newStore is a real hfsc.Store in a temporary root. The root is a directory
// New creates, with mode 0700: t.TempDir itself may grant other users access,
// which New refuses (row S1).
func newStore(t *testing.T) *hfsc.Store {
	t.Helper()
	st, err := hfsc.New(context.Background(), hfsc.Options{Root: filepath.Join(t.TempDir(), "root")})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	return st
}

// assertNothingLeft is the store half of rows N3 and N4: an aborted upload
// leaves no object, charge, staging reservation or publication.
func assertNothingLeft(t *testing.T, st *hfsc.Store) {
	t.Helper()
	u := st.Usage()
	var pools int64
	for _, v := range u.Pools {
		pools += v
	}
	if u.Objects != 0 || u.Publications != 0 || u.Committed != 0 || u.Staging != 0 || u.Uploads != 0 || pools != 0 {
		t.Errorf("the aborted upload left %+v; want no object, charge, upload or publication", u)
	}
}

// ingest stores resp's body in st, as the adopters do.
func ingest(st *hfsc.Store, resp *Response, class hfsc.MediaClass) error {
	ctx, cancel := context.WithTimeout(context.Background(), testWait)
	defer cancel()
	defer resp.Body.Close()
	_, err := st.Ingest(ctx, resp.Body, hfsc.IngestSpec{
		Name: resp.Name, MediaType: resp.MediaType, Size: max(resp.Length, 0), Class: class, OperationKey: opKey,
	})
	return err
}
