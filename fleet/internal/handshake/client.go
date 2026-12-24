package handshake

import (
	"encoding/hex"
	"errors"
)

// ErrUnavailable means the client refused the broker and no commit is in doubt.
var ErrUnavailable = errors.New("handshake: unavailable")

// ErrUncertain means the client refused the broker after a commit was sent.
var ErrUncertain = errors.New("handshake: uncertain")

// Client is the producer side of one handshake.
type Client struct {
	Protocol   Protocol
	Key        []byte
	Hello      Hello
	CommitSent bool
}

// OnResult verifies the server proof before sending auth. A forged proof
// returns an error and does not call send.
func (c *Client) OnResult(result Result, proofHex string, send func([]byte) error) error {
	if err := c.verify(result, proofHex); err != nil {
		return err
	}
	transcript, err := Transcript(c.Protocol.Labels, c.Hello, result, c.Protocol.Extend)
	if err != nil {
		return err
	}
	mac, err := MAC(c.Key, c.Protocol.Labels.ClientProof, transcript)
	if err != nil {
		return err
	}
	return send([]byte(hex.EncodeToString(mac)))
}

func (c *Client) verify(result Result, proofHex string) error {
	if !subset(result.Protocol, c.Hello.Protocols) || !c.profilesOK(result.Profiles) || !subsetList(result.Encodings, c.Hello.Encodings) {
		return c.refuse()
	}
	transcript, err := Transcript(c.Protocol.Labels, c.Hello, result, c.Protocol.Extend)
	if err != nil {
		return err
	}
	want, err := MAC(c.Key, c.Protocol.Labels.ServerProof, transcript)
	if err != nil {
		return err
	}
	if !Verify(proofHex, want) {
		return c.refuse()
	}
	return nil
}

// profilesOK is A.6 step 3's profile check. Under SelectEcho the result
// must equal the offer: the same length and the same elements in the same
// order (A.6.1; row G39). Under SelectIntersect it is A.6's subset check.
func (c *Client) profilesOK(selected []string) bool {
	if c.Protocol.Selection != SelectEcho {
		return subsetList(selected, c.Hello.Profiles)
	}
	if len(selected) != len(c.Hello.Profiles) {
		return false
	}
	for i := range selected {
		if selected[i] != c.Hello.Profiles[i] {
			return false
		}
	}
	return true
}

func (c *Client) refuse() error {
	if c.CommitSent {
		return ErrUncertain
	}
	return ErrUnavailable
}

func subset(got string, offered []string) bool {
	for _, s := range offered {
		if s == got {
			return true
		}
	}
	return false
}

func subsetList(selected, offered []string) bool {
	for _, s := range selected {
		if !subset(s, offered) {
			return false
		}
	}
	return true
}
