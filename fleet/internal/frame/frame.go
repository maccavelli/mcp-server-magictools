// Package frame is a 4-byte big-endian length-prefixed frame codec.
//
// Ceilings belong to the codec, not to the package. Two listeners in one
// process do not share them. The ceiling is checked before the body is
// allocated (0044-MADR section 7, rows W3 and P9).
package frame

import (
	"encoding/binary"
	"errors"
	"io"
	"math"
)

// HFSC pre-authentication and post-authentication ceilings.
const (
	HFSCPreAuth = 4 << 10
	HFSCAuthed  = 2 << 20
)

// ErrCeiling means the length prefix is zero or above this codec's ceiling.
// The body has not been read.
var ErrCeiling = errors.New("frame: length above ceiling")

// ErrMalformed means the frame could not be read in full.
var ErrMalformed = errors.New("frame: malformed frame")

// Ceilings are one listener's frame limits, in bytes.
type Ceilings struct {
	PreAuth int
	Authed  int
}

// HFSCCeilings returns HFSC's 4 KiB and 2 MiB ceilings.
func HFSCCeilings() Ceilings {
	return Ceilings{PreAuth: HFSCPreAuth, Authed: HFSCAuthed}
}

// Codec reads and writes frames for one listener.
type Codec struct {
	ceilings Ceilings
	authed   bool
}

// New returns a codec with its own ceilings. A non-positive pre-auth ceiling,
// or an authenticated ceiling below it, is rejected.
func New(c Ceilings) (*Codec, error) {
	if c.PreAuth <= 0 || c.Authed < c.PreAuth {
		return nil, errors.New("frame: ceilings must be positive and the authenticated ceiling at least the pre-auth ceiling")
	}
	return &Codec{ceilings: c}, nil
}

// SetAuthenticated selects the post-authentication ceiling.
func (c *Codec) SetAuthenticated(v bool) {
	c.authed = v
}

// Ceilings returns the ceilings this codec was built with.
func (c *Codec) Ceilings() Ceilings {
	return c.ceilings
}

// limit returns this codec's current ceiling. It reads the codec's own
// fields. It does not read a package variable.
func (c *Codec) limit() (uint64, error) {
	ceilings := c.ceilings
	n := ceilings.PreAuth
	if c.authed {
		n = ceilings.Authed
	}
	if n <= 0 {
		return 0, ErrCeiling
	}
	return uint64(n), nil //nolint:gosec // G115: n is positive and a frame ceiling, far below 2^63
}

// Read reads one frame. A length above the ceiling returns ErrCeiling before
// any body byte is read.
func (c *Codec) Read(r io.Reader) ([]byte, error) {
	var prefix [4]byte
	if _, err := io.ReadFull(r, prefix[:]); err != nil {
		return nil, err
	}
	n64 := uint64(binary.BigEndian.Uint32(prefix[:]))
	limit, err := c.limit()
	if err != nil {
		return nil, err
	}
	if n64 == 0 || n64 > limit {
		return nil, ErrCeiling
	}
	body := make([]byte, n64)
	if _, err := io.ReadFull(r, body); err != nil {
		return nil, ErrMalformed
	}
	return body, nil
}

// Write writes one frame. A body that does not fit the ceiling is not written.
func (c *Codec) Write(w io.Writer, body []byte) error {
	limit, err := c.limit()
	if err != nil {
		return err
	}
	if len(body) == 0 || uint64(len(body)) > limit || uint64(len(body)) > math.MaxUint32 {
		return ErrCeiling
	}
	var prefix [4]byte
	binary.BigEndian.PutUint32(prefix[:], uint32(len(body))) //nolint:gosec // G115: len(body) was checked against MaxUint32
	if _, err := w.Write(prefix[:]); err != nil {
		return err
	}
	_, err = w.Write(body)
	return err
}
