package broker

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"sync"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc"
	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc/wire"
	"github.com/maccavelli/mcp-server-magictools/fleet/internal/handshake"
)

// maxSessions is the number of sessions one grant may authenticate (C6).
const maxSessions = 4

// GrantSpec is what the host knows about one tools/call when it mints a grant
// (MADR section 9, Appendix A.3's broker grant record).
type GrantSpec struct {
	// Audience is the publications' audience, at most 256 bytes.
	Audience        string
	Server          string
	Tool            string
	ChildGeneration uint64
	CallID          string
	// Classes are the tool's declared classes; at least one.
	Classes []hfsc.MediaClass
	// CallTimeout is the tools/call's timeout; it must be positive.
	CallTimeout time.Duration
	// MaxBytes bounds the bytes uploaded under the grant; 0 leaves only the
	// class caps (row A4).
	MaxBytes int64
	// MaxObjects bounds the uploads begun under the grant; 0 means no bound.
	MaxObjects int64
}

// Grant is what the host sends the child in _meta: the grant's ID, its
// secret and its expiry (Appendix A.3).
type Grant struct {
	ID        string
	Secret    string
	ExpiresAt time.Time
}

// grant is one entry of the broker's table. Its session fields are guarded
// by the Server's mutex; its uploads by its own.
type grant struct {
	id, secret string
	audience   string
	server     string
	tool       string
	childGen   uint64
	callID     string
	classes    []hfsc.MediaClass
	maxBytes   int64
	maxObjects int64
	expires    time.Time
	sessions   int
	live       *conn
	revoked    bool

	mu      sync.Mutex
	allocs  map[string]*alloc // by operation key
	uploads map[string]*alloc // by upload ID
	pubs    map[hfsc.PublicationID]struct{}
	used    int64 // bytes charged under the grant
	begun   int64 // uploads begun and not aborted
}

// Mint records a grant for one tools/call and returns what the child gets.
// Its expiry is mint time plus the shorter of the call's timeout and the
// longest class deadline among the tool's classes (row A14).
func (s *Server) Mint(spec GrantSpec) (Grant, error) {
	if spec.CallTimeout <= 0 || len(spec.Classes) == 0 || len(spec.Audience) > 256 {
		return Grant{}, fmt.Errorf("%w: grant spec", hfsc.ErrInvalid)
	}
	var longest time.Duration
	for _, c := range spec.Classes {
		p, ok := s.policies[c]
		if !ok {
			return Grant{}, fmt.Errorf("%w: grant class", hfsc.ErrInvalid)
		}
		longest = max(longest, p.Deadline)
	}
	ttl := min(spec.CallTimeout, longest)
	var id [16]byte
	var key [32]byte
	_, _ = rand.Read(id[:])
	_, _ = rand.Read(key[:])
	g := &grant{id: hex.EncodeToString(id[:]), secret: base64.RawURLEncoding.EncodeToString(key[:]),
		audience: spec.Audience, server: spec.Server, tool: spec.Tool, childGen: spec.ChildGeneration,
		callID: spec.CallID, classes: append([]hfsc.MediaClass(nil), spec.Classes...), maxBytes: spec.MaxBytes,
		maxObjects: spec.MaxObjects, expires: s.now().Add(ttl), allocs: map[string]*alloc{},
		uploads: map[string]*alloc{}, pubs: map[hfsc.PublicationID]struct{}{}}
	clear(key[:])
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return Grant{}, ErrServerClosed
	}
	s.grants[g.id] = g
	return Grant{ID: g.id, Secret: g.secret, ExpiresAt: g.expires}, nil
}

// RevokeGrant ends a grant when its tools/call completes for any reason: the
// table entry is deleted, every session it authenticated is closed and its
// uncommitted uploads are aborted; committed publications are kept (row A13).
// Revoking an unknown grant does nothing.
func (s *Server) RevokeGrant(id string) {
	s.mu.Lock()
	g := s.grants[id]
	if g == nil {
		s.mu.Unlock()
		return
	}
	delete(s.grants, id)
	g.revoked = true
	g.secret = ""
	live := g.live
	g.live = nil
	s.mu.Unlock()
	if live != nil {
		live.close()
	}
	g.abortAll()
}

// lookup is the handshake's view of the table.
func (s *Server) lookup(id string) (handshake.Grant, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	g := s.grants[id]
	if g == nil {
		return handshake.Grant{}, false
	}
	return handshake.Grant{ID: g.id, Secret: g.secret, Expires: g.expires, Revoked: g.revoked, Sessions: g.sessions}, true
}

// limitsFor is the informational limits object of a grant's auth result; an
// unknown grant gets nil, so the handshake's zero object is used.
func (s *Server) limitsFor(id string) []byte {
	s.mu.Lock()
	g := s.grants[id]
	s.mu.Unlock()
	if g == nil {
		return nil
	}
	l := &wire.Limits{MaxFrameBytes: 2 * mib, MaxPartBytes: largePart, MaxWindow: maxWindow, Classes: g.classes,
		MaxBytes: g.maxBytes, MaxObjects: g.maxObjects, ExpiresAt: stamp(g.expires)}
	b, err := wire.Encode(l)
	if err != nil {
		return nil
	}
	return b
}

// authenticate runs step 5's atomic part after a verified client proof:
// usable is checked again, the grant's older live session is closed (newest
// wins), and the session count moves (rows A16, T9). It returns the grant, or
// nil when the session must be closed with no response.
func (s *Server) authenticate(c *conn, id string) *grant {
	s.mu.Lock()
	g := s.grants[id]
	if s.closed || g == nil || g.revoked || !s.now().Before(g.expires) || g.sessions >= maxSessions {
		s.mu.Unlock()
		return nil
	}
	old := g.live
	g.live = c
	g.sessions++
	s.mu.Unlock()
	if old != nil {
		old.close()
	}
	return g
}

// usable reports whether g may still serve requests.
func (s *Server) usable(g *grant) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return !g.revoked && s.now().Before(g.expires) && s.grants[g.id] == g
}

// abortAll aborts every uncommitted upload of the grant.
func (g *grant) abortAll() {
	g.mu.Lock()
	defer g.mu.Unlock()
	for _, a := range g.allocs {
		if a.state == hfsc.StateReceiving {
			g.dropLocked(a)
		}
	}
}

// dropLocked aborts an uncommitted allocation and frees its operation key
// (row G20).
func (g *grant) dropLocked(a *alloc) {
	if a.state == hfsc.StateReceiving {
		a.abortEngine()
	}
	a.state = hfsc.StateAborted
	delete(g.allocs, a.key)
	delete(g.uploads, a.uploadID)
	g.used -= a.charged
	g.begun--
}

// abortEngine aborts the engine's upload; the engine's Abort never fails.
func (a *alloc) abortEngine() {
	if a.sp != nil {
		discard(a.sp.Abort(context.Background()))
		return
	}
	if a.up != nil {
		discard(a.up.Abort(context.Background()))
	}
}

func stamp(t time.Time) string { return t.UTC().Truncate(time.Second).Format(time.RFC3339) }
