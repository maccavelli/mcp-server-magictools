package broker

import (
	"slices"
	"testing"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc"
	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc/wire"
)

// helloShape is what an observer can see of a hello reply: whether it is a
// result, its members' lengths and the selection.
type helloShape struct {
	result                    bool
	protocol                  string
	profiles, encodings       []string
	nonceLen, proofLen, total int
}

func shapeOf(t *testing.T, reply []byte) helloShape {
	t.Helper()
	if reply == nil {
		return helloShape{}
	}
	r := parseReply(t, reply)
	if r.Error != nil || r.Result == nil {
		return helloShape{total: len(reply)}
	}
	var hr wire.HelloResult
	if err := wire.Decode(r.Result, &hr); err != nil {
		t.Fatalf("hello result: %v", err)
	}
	return helloShape{result: true, protocol: hr.Protocol, profiles: hr.Profiles, encodings: hr.Encodings,
		nonceLen: len(hr.ServerNonce), proofLen: len(hr.ServerProof), total: len(reply)}
}

func sameShape(a, b helloShape) bool {
	return a.result == b.result && a.protocol == b.protocol && slices.Equal(a.profiles, b.profiles) &&
		slices.Equal(a.encodings, b.encodings) && a.nonceLen == b.nonceLen && a.proofLen == b.proofLen &&
		a.total == b.total
}

// TestGrantUnknownIndistinguishable (row A3): hello for an unknown, expired,
// revoked, exhausted or currently attached grant is answered by the same code
// as a usable one, with the same shape, selection and lengths; a failed auth
// closes with no response and allocates nothing.
func TestGrantUnknownIndistinguishable(t *testing.T) {
	e := newEnv(t, nil)
	usable := e.mint(t)
	expired := e.mint(t)
	revoked := e.mint(t)
	e.srv.RevokeGrant(revoked.ID)
	exhausted := e.mint(t)
	for range maxSessions {
		e.session(t, exhausted)
	}
	attached := e.mint(t)
	e.session(t, attached)
	e.srv.mu.Lock()
	e.srv.grants[expired.ID].expires = e.clock.now().Add(-time.Second)
	e.srv.mu.Unlock()

	ref := shapeOf(t, e.dialRaw(t).hello(helloOffer(usable.ID)))
	if !ref.result || ref.proofLen != 64 || ref.nonceLen != 64 {
		t.Fatalf("usable grant's hello reply %+v", ref)
	}
	states := map[string]string{"unknown": randHex(16), "expired": expired.ID, "revoked": revoked.ID,
		"exhausted": exhausted.ID, "attached": attached.ID}
	for name, id := range states {
		c := e.dialRaw(t)
		got := shapeOf(t, c.hello(helloOffer(id)))
		if !sameShape(got, ref) {
			t.Errorf("%s grant: hello reply %+v differs from a usable grant's %+v", name, got, ref)
			continue
		}
		before := e.store.Usage().Uploads
		if err := c.send(c.request("hfsc.auth", map[string]string{"clientProof": randHex(32)})); err == nil && !c.closed() {
			t.Errorf("%s grant: a failed auth was answered", name)
		}
		if e.store.Usage().Uploads != before {
			t.Errorf("%s grant: a failed auth allocated", name)
		}
	}
}

// TestUnknownGrantSameCodePath (row A3): selection depends only on the offer
// and the broker's configuration, never on the grant, and an unknown grant
// is never answered early: it gets a server proof like any other.
func TestUnknownGrantSameCodePath(t *testing.T) {
	e := newEnv(t, nil)
	known := e.mint(t, hfsc.ClassText)
	offers := [][]string{{"jsonrpc"}, {"spool"}, {"spool", "jsonrpc"}, {"jsonrpc", "spool"}}
	for _, offer := range offers {
		k := shapeOf(t, e.dialRaw(t).hello(helloOffer(known.ID, offer...)))
		u := shapeOf(t, e.dialRaw(t).hello(helloOffer(randHex(16), offer...)))
		if !u.result || u.proofLen != 64 {
			t.Fatalf("offer %v: an unknown grant was answered without a server proof (%+v)", offer, u)
		}
		if !slices.Equal(k.profiles, offer) || !slices.Equal(u.profiles, k.profiles) {
			t.Errorf("offer %v: selected %v for a known grant and %v for an unknown one", offer, k.profiles, u.profiles)
		}
	}
}
