package remote

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"sync"

	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc"
	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc/wire"
)

// maxRead is the largest read the broker serves in one request (section 8:
// at most the session's part size, 1 MiB).
const maxRead = 1 << 20

// Stat returns the descriptor of a publication created under this session's
// grant (row A12).
func (c *Client) Stat(ctx context.Context, id hfsc.PublicationID) (hfsc.Descriptor, error) {
	var sr wire.StatResult
	if err := c.call(ctx, "hfsc.stat", &wire.StatParams{Publication: string(id)}, &sr); err != nil {
		return hfsc.Descriptor{}, err
	}
	return descriptorOf(&sr.Descriptor), nil
}

// Open returns a read handle over hfsc.read; the broker holds the lease until
// Close sends release. Each part's digest is checked against its bytes.
func (c *Client) Open(ctx context.Context, id hfsc.PublicationID) (hfsc.Object, error) {
	d, err := c.Stat(ctx, id)
	if err != nil {
		return nil, err
	}
	return &object{c: c, id: id, desc: d}, nil
}

type object struct {
	c    *Client
	id   hfsc.PublicationID
	desc hfsc.Descriptor

	mu     sync.Mutex
	off    int64
	closed bool
}

func (o *object) Descriptor() hfsc.Descriptor { return o.desc }

func (o *object) ReadAt(p []byte, off int64) (int, error) {
	o.mu.Lock()
	closed := o.closed
	o.mu.Unlock()
	if closed {
		return 0, &hfsc.Error{Op: "read", Code: hfsc.CodeStateConflict, Err: hfsc.ErrClosed}
	}
	if off < 0 {
		return 0, errors.New("remote: negative offset")
	}
	total := 0
	for total < len(p) {
		at := off + int64(total)
		if at >= o.desc.Size {
			return total, io.EOF
		}
		length := min(int64(len(p)-total), maxRead, o.desc.Size-at)
		var rr wire.ReadResult
		err := o.c.call(context.Background(), "hfsc.read", &wire.ReadParams{Publication: string(o.id), Offset: at,
			Length: length}, &rr)
		if err != nil {
			return total, err
		}
		data := rr.Payload()
		sum := sha256.Sum256(data)
		if hex.EncodeToString(sum[:]) != rr.PartSha256 || rr.Offset != at || len(data) == 0 {
			return total, &hfsc.Error{Op: "read", Code: hfsc.CodeIntegrityFailure, Err: hfsc.ErrIntegrity}
		}
		total += copy(p[total:], data)
	}
	return total, nil
}

func (o *object) Read(p []byte) (int, error) {
	o.mu.Lock()
	off := o.off
	o.mu.Unlock()
	n, err := o.ReadAt(p, off)
	o.mu.Lock()
	o.off += int64(n)
	o.mu.Unlock()
	if n > 0 && errors.Is(err, io.EOF) {
		err = nil
	}
	return n, err
}

func (o *object) Seek(offset int64, whence int) (int64, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	var abs int64
	switch whence {
	case io.SeekStart:
		abs = offset
	case io.SeekCurrent:
		abs = o.off + offset
	case io.SeekEnd:
		abs = o.desc.Size + offset
	default:
		return 0, errors.New("remote: invalid whence")
	}
	if abs < 0 {
		return 0, errors.New("remote: negative position")
	}
	o.off = abs
	return abs, nil
}

func (o *object) WriteTo(w io.Writer) (int64, error) {
	buf := make([]byte, maxRead)
	var total int64
	for {
		n, err := o.Read(buf)
		if n > 0 {
			m, werr := w.Write(buf[:n])
			total += int64(m)
			if werr != nil {
				return total, werr
			}
		}
		if errors.Is(err, io.EOF) {
			return total, nil
		}
		if err != nil {
			return total, err
		}
	}
}

// Close releases the broker's lease; it is idempotent.
func (o *object) Close() error {
	o.mu.Lock()
	if o.closed {
		o.mu.Unlock()
		return nil
	}
	o.closed = true
	o.mu.Unlock()
	err := o.c.call(context.Background(), "hfsc.release", &wire.ReleaseParams{Publication: string(o.id)},
		&wire.ReleaseResult{})
	if errors.Is(err, errTransport) {
		return nil
	}
	return err
}
