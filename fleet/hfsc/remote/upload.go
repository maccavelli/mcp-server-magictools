package remote

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"hash"
	"io"
	"os"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc"
	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc/wire"
)

const (
	profileRPC   = "jsonrpc"
	profileSpool = "spool"
	opWrite      = "write"
)

// upload is an hfsc.Upload over the session: parts of the planned size under
// jsonrpc, or the broker's spool file under spool.
type upload struct {
	c        *Client
	key      hfsc.OperationKey
	uploadID string
	epoch    string
	part     int64
	expires  time.Time
	spool    *os.File

	buf     []byte
	next    int64 // bytes the broker acknowledged
	n       int64 // bytes Write accepted
	sum     hash.Hash
	state   hfsc.State
	receipt *hfsc.Receipt
	err     error
	// open is true while the broker may still hold the allocation receiving:
	// from begin until a commit succeeds or hfsc.abort has been sent (row
	// G27).
	open bool
}

func beginParams(spec hfsc.IngestSpec, profile string) *wire.BeginParams {
	p := &wire.BeginParams{OperationKey: string(spec.OperationKey), Name: spec.Name, MediaType: spec.MediaType,
		Digest: string(spec.Digest), Profile: profile}
	if spec.Size > 0 {
		size := spec.Size
		p.Size = &size
	}
	if spec.TTL > 0 {
		p.TTLSeconds = int64(spec.TTL / time.Second)
	}
	return p
}

// Create begins an upload under the session's grant. With spool negotiated it
// asks for spool; when the broker returns a spool path this producer cannot
// open, it says so before writing any byte (abort, reason cancelled) and
// begins again under the same operation key with jsonrpc (rows T13, G20).
func (c *Client) Create(ctx context.Context, spec hfsc.IngestSpec) (hfsc.Upload, error) {
	profile := profileRPC
	if c.spoolNegotiated() {
		profile = profileSpool
	}
	var br wire.BeginResult
	if err := c.call(ctx, "hfsc.begin", beginParams(spec, profile), &br); err != nil {
		return nil, err
	}
	u := &upload{c: c, key: spec.OperationKey, uploadID: br.UploadID, epoch: br.Epoch, part: br.PartBytes,
		expires: parseStamp(br.ExpiresAt), sum: sha256.New(), state: hfsc.StateReceiving, open: true}
	if br.SpoolPath == "" {
		return u, nil
	}
	f, err := c.openSpool(br.SpoolPath)
	if err == nil {
		u.spool = f
		return u, nil
	}
	if err := c.call(ctx, "hfsc.abort", &wire.AbortParams{UploadID: br.UploadID, Epoch: br.Epoch,
		Reason: "cancelled"}, &wire.AbortResult{}); err != nil {
		return nil, err
	}
	br = wire.BeginResult{}
	if err := c.call(ctx, "hfsc.begin", beginParams(spec, profileRPC), &br); err != nil {
		return nil, err
	}
	u.uploadID, u.epoch, u.part, u.expires = br.UploadID, br.Epoch, br.PartBytes, parseStamp(br.ExpiresAt)
	return u, nil
}

// transferCtx bounds one request by the class deadline the broker gave this
// upload; both ends share it (row T10).
func (u *upload) transferCtx(ctx context.Context) (context.Context, context.CancelFunc, error) {
	left := u.expires.Sub(u.c.clock())
	if left <= 0 {
		return nil, nil, &hfsc.Error{Op: opWrite, Code: hfsc.CodeExpired, Err: hfsc.ErrExpired}
	}
	ctx, cancel := context.WithTimeout(ctx, left)
	return ctx, cancel, nil
}

func (u *upload) fail(err error) error {
	if u.err == nil {
		u.err = err
	}
	if u.state == hfsc.StateReceiving {
		u.state = hfsc.StateAborted
		if u.spool != nil {
			discard(u.spool.Close())
			u.spool = nil
		}
	}
	return err
}

func (u *upload) Write(p []byte) (int, error) {
	if u.state != hfsc.StateReceiving {
		if u.err != nil {
			return 0, u.err
		}
		return 0, &hfsc.Error{Op: opWrite, Code: hfsc.CodeStateConflict, Err: hfsc.ErrClosed}
	}
	if !u.c.clock().Before(u.expires) {
		discard(u.Abort(context.Background()))
		u.err = &hfsc.Error{Op: opWrite, Code: hfsc.CodeExpired, Err: hfsc.ErrExpired}
		return 0, u.err
	}
	if u.spool != nil {
		n, err := u.spool.Write(p)
		u.sum.Write(p[:n])
		u.n += int64(n)
		if err != nil {
			return n, u.fail(fmt.Errorf("remote: spool write: %w", err))
		}
		return n, nil
	}
	u.buf = append(u.buf, p...)
	u.n += int64(len(p))
	u.sum.Write(p)
	for int64(len(u.buf)) >= u.part {
		if err := u.flush(context.Background(), u.buf[:u.part]); err != nil {
			return len(p), err
		}
		u.buf = u.buf[u.part:]
	}
	return len(p), nil
}

// flush sends one part at the next offset.
func (u *upload) flush(ctx context.Context, data []byte) error {
	ctx, cancel, err := u.transferCtx(ctx)
	if err != nil {
		return u.fail(err)
	}
	defer cancel()
	sum := sha256.Sum256(data)
	var wr wire.WriteResult
	err = u.c.call(ctx, "hfsc.write", &wire.WriteParams{UploadID: u.uploadID, Epoch: u.epoch, Offset: u.next,
		Length: int64(len(data)), PartSha256: hex.EncodeToString(sum[:]), Data: base64.StdEncoding.EncodeToString(data)}, &wr)
	if err != nil {
		return u.fail(err)
	}
	u.next = wr.NextOffset
	return nil
}

func (u *upload) ReadFrom(r io.Reader) (int64, error) {
	buf := make([]byte, 32<<10)
	var total int64
	for {
		n, rerr := r.Read(buf)
		if n > 0 {
			w, werr := u.Write(buf[:n])
			total += int64(w)
			if werr != nil {
				return total, werr
			}
		}
		if errors.Is(rerr, io.EOF) {
			return total, nil
		}
		if rerr != nil {
			return total, u.fail(fmt.Errorf("hfsc: source: %w", rerr))
		}
	}
}

// Commit sends the last part, then commit with the counted size and digest. A
// connection lost once commit was sent is ErrUncertain; Status resolves it.
func (u *upload) Commit(ctx context.Context) (*hfsc.Receipt, error) {
	switch u.state {
	case hfsc.StateCommitted:
		return u.receipt, nil
	case hfsc.StateReceiving:
	default:
		if u.err != nil {
			return nil, u.err
		}
		return nil, &hfsc.Error{Op: "commit", Code: hfsc.CodeStateConflict, Err: hfsc.ErrClosed}
	}
	if u.spool != nil {
		err := u.spool.Close()
		u.spool = nil
		if err != nil {
			return nil, u.fail(fmt.Errorf("remote: spool close: %w", err))
		}
	} else if len(u.buf) > 0 {
		if err := u.flush(ctx, u.buf); err != nil {
			return nil, err
		}
		u.buf = nil
	}
	tctx, cancel, err := u.transferCtx(ctx)
	if err != nil {
		return nil, u.fail(err)
	}
	defer cancel()
	u.c.markSent(u.key)
	var cr wire.CommitResult
	err = u.c.call(tctx, "hfsc.commit", &wire.CommitParams{UploadID: u.uploadID, Epoch: u.epoch, Size: u.n,
		Digest: "sha256:" + hex.EncodeToString(u.sum.Sum(nil))}, &cr)
	if errors.Is(err, errTransport) {
		return nil, uncertain("commit")
	}
	if err != nil {
		return nil, u.fail(err)
	}
	u.state, u.receipt, u.open = hfsc.StateCommitted, receiptOf(&cr.Receipt), false
	return u.receipt, nil
}

// Abort abandons the upload; a committed one is never deleted. It sends
// hfsc.abort once whenever the broker may still hold the allocation, also
// after a local failure, so the broker releases its reservation, slot and key
// (row G27).
func (u *upload) Abort(ctx context.Context) error {
	if u.state == hfsc.StateReceiving {
		u.state = hfsc.StateAborted
		if u.spool != nil {
			discard(u.spool.Close())
			u.spool = nil
		}
	}
	if !u.open {
		return nil
	}
	u.open = false
	err := u.c.call(ctx, "hfsc.abort", &wire.AbortParams{UploadID: u.uploadID, Epoch: u.epoch, Reason: "cancelled"},
		&wire.AbortResult{})
	if errors.Is(err, errTransport) {
		return nil // the session is gone; revocation or shutdown aborts it at the broker
	}
	if u.err != nil {
		// The upload's own failure was reported; this abort only releases the
		// broker's side, so its reply is not returned in its place (row G27).
		discard(err)
		err = nil
	}
	return err
}

// Close aborts if uncommitted; it is idempotent.
func (u *upload) Close() error { return u.Abort(context.Background()) }

// Ingest reads r to EOF into one object; it never closes r. A spec with a
// SourceKey is refused, as the engine's Ingest refuses it.
func (c *Client) Ingest(ctx context.Context, r io.Reader, spec hfsc.IngestSpec) (*hfsc.Receipt, error) {
	if spec.SourceKey != "" {
		return nil, fmt.Errorf("%w: a SourceKey needs IngestFrom", hfsc.ErrInvalid)
	}
	return c.transfer(ctx, r, spec)
}

func (c *Client) transfer(ctx context.Context, r io.Reader, spec hfsc.IngestSpec) (*hfsc.Receipt, error) {
	up, err := c.Create(ctx, spec)
	if err != nil {
		return nil, err
	}
	if _, err := up.ReadFrom(r); err != nil {
		discard(up.Abort(context.Background()))
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		discard(up.Abort(context.Background()))
		return nil, err
	}
	return up.Commit(ctx)
}

// IngestFrom opens the source, streams it and closes it (section 3, row N8).
// Single-flight is the engine's: over a broker every call transfers its own
// bytes.
func (c *Client) IngestFrom(ctx context.Context, open hfsc.Source, spec hfsc.IngestSpec) (*hfsc.Receipt, error) {
	if open == nil {
		return nil, fmt.Errorf("%w: nil source", hfsc.ErrInvalid)
	}
	rc, err := open(ctx)
	if err != nil {
		return nil, fmt.Errorf("hfsc: source: %w", err)
	}
	src := hfsc.ContextReader(ctx, rc)
	defer func() { discard(src.Close()) }()
	return c.transfer(ctx, src, spec)
}
