package handshake

import (
	"encoding/binary"
	"errors"
)

// maxElement is A.6's bound on one LP payload.
const maxElement = 4096

// ErrTranscript means a transcript field cannot be encoded.
var ErrTranscript = errors.New("handshake: transcript")

// lp appends a length-prefixed byte string. len(b) must be at most 4096.
func lp(dst, b []byte) ([]byte, error) {
	if len(b) > maxElement {
		return nil, ErrTranscript
	}
	var n [4]byte
	binary.BigEndian.PutUint32(n[:], uint32(len(b))) //nolint:gosec // G115: len(b) was checked against maxElement
	dst = append(dst, n[:]...)
	return append(dst, b...), nil
}

// list appends LIST(v): a count, then LP of each element, in order.
// An encoding that prefixes the list once and concatenates the elements is
// not used: ["ab","c"] and ["a","bc"] must not collide.
func list(dst []byte, v []string) ([]byte, error) {
	if len(v) > maxElement {
		return nil, ErrTranscript
	}
	var n [4]byte
	binary.BigEndian.PutUint32(n[:], uint32(len(v))) //nolint:gosec // G115: len(v) was checked against maxElement
	dst = append(dst, n[:]...)
	for _, s := range v {
		var err error
		dst, err = lp(dst, []byte(s))
		if err != nil {
			return nil, err
		}
	}
	return dst, nil
}

// AppendLP appends LP(b), A.6's length-prefixed element, to dst. An element
// over 4096 bytes is ErrTranscript. A protocol's Extend builds A.6.1's X
// with it, one member at a time, LP("") for an absent member.
func AppendLP(dst, b []byte) ([]byte, error) { return lp(dst, b) }

// AppendList appends LIST(v), A.6's counted list of LP elements, to dst.
func AppendList(dst []byte, v []string) ([]byte, error) { return list(dst, v) }

// Transcript builds A.6's T for these labels. A non-nil extend is appended,
// which is how another protocol adds members without changing A.6's prefix.
func Transcript(labels Labels, hello Hello, result Result, extend func(Hello, Result) ([]byte, error)) ([]byte, error) {
	var dst []byte
	var err error
	dst, err = lp(dst, []byte(labels.Transcript))
	if err != nil {
		return nil, err
	}
	dst, err = list(dst, hello.Protocols)
	if err != nil {
		return nil, err
	}
	dst, err = list(dst, hello.Profiles)
	if err != nil {
		return nil, err
	}
	dst, err = list(dst, hello.Encodings)
	if err != nil {
		return nil, err
	}
	dst, err = lp(dst, []byte(hello.GrantID))
	if err != nil {
		return nil, err
	}
	dst, err = lp(dst, []byte(hello.ClientNonce))
	if err != nil {
		return nil, err
	}
	dst, err = lp(dst, []byte(result.Protocol))
	if err != nil {
		return nil, err
	}
	dst, err = list(dst, result.Profiles)
	if err != nil {
		return nil, err
	}
	dst, err = list(dst, result.Encodings)
	if err != nil {
		return nil, err
	}
	dst, err = lp(dst, []byte(result.ServerNonce))
	if err != nil {
		return nil, err
	}
	if extend != nil {
		extra, err := extend(hello, result)
		if err != nil {
			return nil, err
		}
		dst = append(dst, extra...)
	}
	return dst, nil
}
