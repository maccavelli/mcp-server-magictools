package httpsrc

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"hash"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc"
)

// body is a Response's content: it counts bytes against MaxSize (row N13),
// fails a stalled read (row N12), resumes once (row N4), and verifies a
// Repr-Digest at EOF (row N3).
type body struct {
	f       *Fetcher
	ctx     context.Context
	cancel  context.CancelCauseFunc
	dcancel context.CancelFunc
	tr      *http.Transport
	client  *http.Client
	timer   *time.Timer
	head    *bufio.Reader
	max     int64

	// Set by start, from the first response.
	url     *url.URL
	length  int64
	etag    string
	want    []byte
	wantSet bool

	// Read's own state.
	sum     hash.Hash
	off     int64
	resumed bool
	err     error

	mu     sync.Mutex
	cur    io.ReadCloser
	closed bool
	once   sync.Once
}

// newBody wraps the first response. The no-progress timer cancels the fetch
// when it fires; it is created stopped, and runs only while a read waits on
// the network (row G59).
func newBody(ctx context.Context, f *Fetcher, cancel context.CancelCauseFunc, dcancel context.CancelFunc,
	tr *http.Transport, client *http.Client, resp *http.Response, maxSize int64) *body {
	b := &body{f: f, ctx: ctx, cancel: cancel, dcancel: dcancel, tr: tr, client: client, max: maxSize, sum: sha256.New(), length: -1}
	b.timer = time.AfterFunc(f.timeouts.noProgress, func() { cancel(ErrStalled) })
	b.timer.Stop()
	pr := &progress{rc: resp.Body, timer: b.timer, bound: f.timeouts.noProgress}
	b.head = bufio.NewReaderSize(pr, sniffLen)
	b.cur = &headCloser{Reader: b.head, c: pr}
	return b
}

// start records what a resume and the EOF check need from the first
// response.
func (b *body) start(resp *http.Response) {
	b.url = resp.Request.URL
	b.length = resp.ContentLength
	b.etag = strongETag(resp.Header.Get("ETag"))
	b.want, b.wantSet = reprDigest(resp.Header.Values("Repr-Digest"))
}

// progress runs the no-progress timer for each read of the network: armed
// when the read starts, stopped when it returns (rows N12, G59). A slow body
// that keeps making progress runs to the class deadline, and time the caller
// spends between reads never counts.
type progress struct {
	rc    io.ReadCloser
	timer *time.Timer
	bound time.Duration
}

func (p *progress) Read(b []byte) (int, error) {
	p.timer.Reset(p.bound)
	n, err := p.rc.Read(b)
	p.timer.Stop()
	return n, err
}

func (p *progress) Close() error { return p.rc.Close() }

type headCloser struct {
	*bufio.Reader
	c io.Closer
}

func (h *headCloser) Close() error { return h.c.Close() }

func (b *body) Read(p []byte) (int, error) {
	if b.err != nil {
		return 0, b.err
	}
	if len(p) == 0 {
		return 0, nil
	}
	// The room is max-off+1 bytes, compared without overflow, so a MaxSize of
	// math.MaxInt64 still reads (row G55).
	if int64(len(p))-1 > b.max-b.off {
		p = p[:b.max-b.off+1]
	}
	b.mu.Lock()
	cur := b.cur
	b.mu.Unlock()
	n, err := cur.Read(p)
	if int64(n) > b.max-b.off {
		n = int(b.max - b.off)
		b.fail(fmt.Errorf("%w: body over %d bytes", hfsc.ErrTooLarge, b.max))
	}
	b.sum.Write(p[:n])
	b.off += int64(n)
	switch {
	case b.err != nil:
		return n, b.err
	case err == nil:
		return n, nil
	case errors.Is(err, io.EOF):
		return n, b.atEOF()
	}
	if rerr := b.resume(err); rerr != nil {
		b.fail(rerr)
		return n, b.err
	}
	return n, nil
}

// atEOF checks the length and the Repr-Digest of the whole object (row N3).
func (b *body) atEOF() error {
	if b.length >= 0 && b.off != b.length {
		b.fail(fmt.Errorf("%w: %d of %d bytes", errResume, b.off, b.length))
		return b.err
	}
	if b.wantSet && !bytes.Equal(b.sum.Sum(nil), b.want) {
		b.fail(fmt.Errorf("%w: Repr-Digest mismatch", hfsc.ErrIntegrity))
		return b.err
	}
	b.err = io.EOF
	return io.EOF
}

func (b *body) fail(err error) {
	b.err = fmt.Errorf("httpsrc: body: %w", err)
	b.f.log.Debug("httpsrc: fetch failed", "step", "body", "error", b.err.Error())
}

// resume is row N4: after a mid-body failure, once, only with a strong ETag
// and a known length, via Range and If-Range. A 206 must start at the offset
// and keep the complete length; a 200 is ErrRestart; anything else aborts.
func (b *body) resume(cause error) error {
	cause = scrub(b.ctx, cause)
	if b.ctx.Err() != nil || b.resumed || b.etag == "" || b.length < 0 {
		return cause
	}
	b.resumed = true
	b.timer.Stop()
	b.f.log.Debug("httpsrc: resuming", "offset", b.off)
	resp, err := b.f.get(b.ctx, b.client, b.url, http.Header{
		"Range": {"bytes=" + strconv.FormatInt(b.off, 10) + "-"}, "If-Range": {b.etag},
	})
	if err != nil {
		return err
	}
	if resp.StatusCode == http.StatusOK {
		discard(resp.Body.Close())
		return fmt.Errorf("resume: %w", ErrRestart)
	}
	if err := b.checkPartial(resp); err != nil {
		discard(resp.Body.Close())
		return err
	}
	b.attach(resp)
	return nil
}

func (b *body) checkPartial(resp *http.Response) error {
	if resp.StatusCode != http.StatusPartialContent {
		return fmt.Errorf("%w: status %d", errResume, resp.StatusCode)
	}
	if err := checkEncoding(resp.Header); err != nil {
		return err
	}
	start, complete, ok := parseContentRange(resp.Header.Get("Content-Range"))
	if !ok || start != b.off || complete != b.length {
		return fmt.Errorf("%w: content range", errResume)
	}
	return nil
}

// attach reads the rest from resp.
func (b *body) attach(resp *http.Response) {
	pr := &progress{rc: resp.Body, timer: b.timer, bound: b.f.timeouts.noProgress}
	b.mu.Lock()
	if b.closed {
		b.mu.Unlock()
		discard(resp.Body.Close())
		return
	}
	old := b.cur
	b.cur = pr
	b.mu.Unlock()
	discard(old.Close())
}

// Close ends the fetch; it is safe while a Read is blocked (hfsc.ContextReader
// calls it from another goroutine).
func (b *body) Close() error {
	b.once.Do(func() {
		b.timer.Stop()
		b.cancel(errClosed)
		b.mu.Lock()
		b.closed = true
		cur := b.cur
		b.mu.Unlock()
		discard(cur.Close())
		b.dcancel()
		b.tr.CloseIdleConnections()
	})
	return nil
}

// strongETag returns v when it is a strong entity tag, else "".
func strongETag(v string) string {
	if len(v) < 2 || v[0] != '"' || v[len(v)-1] != '"' {
		return ""
	}
	return v
}

// reprDigest returns the sha-256 member of Repr-Digest (RFC 9530). A member
// that cannot be read is still set, with a nil sum that never matches.
func reprDigest(values []string) (sum []byte, set bool) {
	for _, v := range values {
		for _, member := range strings.Split(v, ",") {
			key, val, ok := strings.Cut(strings.TrimSpace(member), "=")
			if !ok || strings.TrimSpace(key) != "sha-256" {
				continue
			}
			val, _, _ = strings.Cut(val, ";")
			val = strings.TrimSpace(val)
			if len(val) < 2 || val[0] != ':' || val[len(val)-1] != ':' {
				return nil, true
			}
			d, err := base64.StdEncoding.DecodeString(val[1 : len(val)-1])
			if err != nil || len(d) != sha256.Size {
				return nil, true
			}
			return d, true
		}
	}
	return nil, false
}

// parseContentRange reads "bytes first-last/complete".
func parseContentRange(v string) (start, complete int64, ok bool) {
	rest, found := strings.CutPrefix(v, "bytes ")
	if !found {
		return 0, 0, false
	}
	rng, total, found := strings.Cut(rest, "/")
	if !found {
		return 0, 0, false
	}
	first, last, found := strings.Cut(rng, "-")
	if !found {
		return 0, 0, false
	}
	s, err1 := strconv.ParseInt(first, 10, 64)
	e, err2 := strconv.ParseInt(last, 10, 64)
	c, err3 := strconv.ParseInt(total, 10, 64)
	if err1 != nil || err2 != nil || err3 != nil || s < 0 || e < s || e >= c {
		return 0, 0, false
	}
	return s, c, true
}
