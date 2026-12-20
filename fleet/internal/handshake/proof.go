package handshake

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
)

// Proof length after hex decoding.
const proofBytes = 32

// ErrSecret means the grant secret is not a strict 43-character raw-url
// encoding of 32 bytes. The caller treats that as no grant.
var ErrSecret = errors.New("handshake: secret")

// ErrProof means a proof did not verify. The client must not send auth.
var ErrProof = errors.New("handshake: proof")

// MAC is HMAC-SHA-256 over LP(label) || transcript.
func MAC(key []byte, label string, transcript []byte) ([]byte, error) {
	pref, err := lp(nil, []byte(label))
	if err != nil {
		return nil, err
	}
	m := hmac.New(sha256.New, key)
	_, _ = m.Write(pref)
	_, _ = m.Write(transcript)
	return m.Sum(nil), nil
}

// Verify decodes a hex proof and compares the bytes with hmac.Equal.
// It does not compare the hex strings.
func Verify(gotHex string, want []byte) bool {
	decoded, err := hex.DecodeString(gotHex)
	if err != nil {
		return false
	}
	return hmac.Equal(decoded, want)
}

// DecodeSecret decodes a grant secret. 42 or 44 characters, padding, the
// standard alphabet, and non-zero trailing bits are ErrSecret.
func DecodeSecret(secret string) ([]byte, error) {
	if len(secret) != 43 {
		return nil, ErrSecret
	}
	key, err := base64.RawURLEncoding.Strict().DecodeString(secret)
	if err != nil || len(key) != proofBytes {
		return nil, ErrSecret
	}
	return key, nil
}

// AttachProof is the reserved attach construction. It is not a live method.
func AttachProof(key []byte, label, sessionID, grantID string, th []byte) ([]byte, error) {
	var msg []byte
	var err error
	msg, err = lp(msg, []byte(label))
	if err != nil {
		return nil, err
	}
	msg, err = lp(msg, []byte(sessionID))
	if err != nil {
		return nil, err
	}
	msg, err = lp(msg, []byte(grantID))
	if err != nil {
		return nil, err
	}
	msg, err = lp(msg, th)
	if err != nil {
		return nil, err
	}
	m := hmac.New(sha256.New, key)
	_, _ = m.Write(msg)
	return m.Sum(nil), nil
}

// TH is SHA-256 of the transcript.
func TH(transcript []byte) []byte {
	sum := sha256.Sum256(transcript)
	return sum[:]
}
