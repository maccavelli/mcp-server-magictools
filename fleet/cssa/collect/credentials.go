package collect

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/core"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/wire"
	"github.com/maccavelli/mcp-server-magictools/fleet/internal/handshake"
)

// credential is one entry of A.9's table: the key, the role bound at minting
// and never taken from a hello, a producer's binding, and the live sessions.
type credential struct {
	id          string
	secret      string // RawURLEncoding of the 32-byte key
	role        wire.Role
	managed     string
	childGen    uint64
	pid         int
	logsAllowed bool
	revoked     bool
	// admissions are a producer's admitted sessions in the sliding window,
	// oldest first (row A10).
	admissions []time.Time
	sessions   map[*session]struct{}
	// instances are the instanceIds its sessions bound, whose dedup windows
	// its revoke frees (section 8).
	instances map[string]bool
}

// live returns the credential's live session of profile, or nil.
func (cr *credential) live(profile string) *session {
	for s := range cr.sessions {
		if s.profile == profile {
			return s
		}
	}
	return nil
}

// pruneLocked drops the admissions that left the window at now.
func (cr *credential) pruneLocked(now time.Time) {
	i := 0
	for i < len(cr.admissions) && now.Sub(cr.admissions[i]) >= admissionWindow {
		i++
	}
	cr.admissions = cr.admissions[i:]
}

// session is one authenticated session.
type session struct {
	id       string
	cred     *credential
	role     wire.Role
	profile  string
	instance string // bound at hello (row A4); producers only
	interval int
	peerPID  int // diagnostic only (row A5)
	conn     *conn

	// Guarded by the collector's mu.
	claim              string    // the producer's claimed serviceName (row A3)
	lastSeen           time.Time // the last applied heartbeat or batch
	rejectedHeartbeats int       // heartbeats with another instanceId (row A4)
}

// ProducerSpec is a spawn's binding in the credential table (section 7): the
// managed server, the child's process generation and its PID, which is
// diagnostic only (row A5).
type ProducerSpec struct {
	Managed         string
	ChildGeneration uint64
	PID             int
}

// Minted is a producer credential the gateway passes to its child. It prints
// only its ID; Env is the one way to read the secret.
type Minted struct {
	ID  string
	env string
}

// Env is the MCP_CSSA_CREDENTIAL value, <credentialId>.<secret> (owner ruling
// Q1). The gateway puts it in the child's environment and nowhere else.
func (m Minted) Env() string { return m.env }

// String prints the ID and [REDACTED] (row A9).
func (m Minted) String() string { return m.ID + ".[REDACTED]" }

// GoString prints what String does.
func (m Minted) GoString() string { return m.String() }

// LogValue prints the ID and [REDACTED] (row A9).
func (m Minted) LogValue() slog.Value {
	return slog.GroupValue(slog.String("id", m.ID), slog.String("secret", "[REDACTED]"))
}

// mintKey draws a credential ID and secret (A.9): hex of 16 bytes and the
// RawURLEncoding of 32 bytes, both from crypto/rand.
func mintKey() (id, secret string, err error) {
	id, err = randomHex(16)
	if err != nil {
		return "", "", err
	}
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return "", "", err
	}
	return id, base64.RawURLEncoding.EncodeToString(key), nil
}

// MintProducer mints the per-spawn producer credential of section 7: bound to
// the managed server, the child generation and the PID, with logsAllowed
// (owner rulings Q23, Q28), valid until Revoke.
func (c *Collector) MintProducer(s ProducerSpec) (Minted, error) {
	if s.Managed == "" || s.Managed == "*" || len(s.Managed) > 128 {
		return Minted{}, fmt.Errorf("collect: managed server name %q", s.Managed)
	}
	id, secret, err := mintKey()
	if err != nil {
		return Minted{}, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return Minted{}, ErrClosed
	}
	c.creds[id] = &credential{id: id, secret: secret, role: wire.RoleProducer, managed: s.Managed,
		childGen: s.ChildGeneration, pid: s.PID, logsAllowed: true, sessions: map[*session]struct{}{}}
	// 0047 row LP4: a new instance has opened no session; the last bit stays.
	st := c.cutoverLocked(s.Managed)
	st.newest, st.current = id, false
	return Minted{ID: id, env: id + "." + secret}, nil
}

// Revoke revokes a credential, as the gateway does when a producer's child
// exits (row A7): every live session of it is sent cssa.closing with reason
// revoked and closed, all at once, until ctx ends, when the rest are closed
// with no notification (row A38), and a later hello with it is not usable.
// When no unrevoked producer credential of its managed server remains, that
// server's ingress is closed; its stores are kept an hour (row D26). It
// returns ctx's error when ctx ended before every session was notified.
func (c *Collector) Revoke(ctx context.Context, id string) error {
	c.mu.Lock()
	cr := c.creds[id]
	if cr == nil || cr.revoked {
		c.mu.Unlock()
		return nil
	}
	cr.revoked = true
	var closing []*conn
	for s := range cr.sessions {
		closing = append(closing, s.conn)
	}
	if st := c.cutover[cr.managed]; cr.role == wire.RoleProducer && st != nil && st.newest == cr.id {
		st.current = false // row LP4: the instance ended; last is kept
	}
	var in *cssa.Ingress
	if cr.role == wire.RoleProducer && !c.producerLeftLocked(cr.managed) {
		in = c.ingresses[cr.managed]
		delete(c.ingresses, cr.managed)
		c.endedLocked(cr.managed) // row D12: stopped or unavailable
	}
	instances := cr.instances
	c.mu.Unlock()
	err := closeAll(ctx, closing, reasonRevoked)
	if in != nil {
		discard(in.Close())
	}
	// Section 8: an instance's dedup windows are freed when its credential
	// is revoked.
	c.dropStreams(cr.managed, instances)
	return err
}

// producerLeftLocked reports whether managed has an unrevoked producer
// credential.
func (c *Collector) producerLeftLocked(managed string) bool {
	for _, cr := range c.creds {
		if cr.role == wire.RoleProducer && cr.managed == managed && !cr.revoked {
			return true
		}
	}
	return false
}

// lookupGrant is the Machine's lookup: the table entry as A.6.1's Grant, the
// role and logsAllowed in its Ext for wire's UsableHello.
func (c *Collector) lookupGrant(id string) (handshake.Grant, bool) {
	if c.lookups != nil {
		c.lookups()
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	cr := c.creds[id]
	if cr == nil {
		return handshake.Grant{}, false
	}
	return handshake.Grant{ID: cr.id, Secret: cr.secret, Revoked: cr.revoked,
		Ext: wire.CredentialEntry{Role: cr.role, LogsAllowed: cr.logsAllowed, Revoked: cr.revoked}}, true
}

// secrets lists every secret in the table, for the frame tap's scrub.
func (c *Collector) secrets() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]string, 0, len(c.creds))
	for _, cr := range c.creds {
		out = append(out, cr.secret)
	}
	return out
}

// errNotUsable closes an auth with no response (A.9 step 5; rows A29, G41).
var errNotUsable = errors.New("collect: the credential is revoked or not usable")

// authorize is A.9 step 5 for one connection (rows A10, A11, A21, A25, A29):
// the credential's table entry re-read under the collector's lock, the cap
// checked and the session counted in that one critical section. A refused
// attempt counts nothing and evicts nothing.
func (c *Collector) authorize(cn *conn, ac handshake.AuthContext) (handshake.Admission, error) {
	if c.authPause != nil {
		c.authPause()
	}
	ext, ok := ac.Hello.Ext.(wire.HelloExt)
	if !ok || len(ac.Result.Profiles) != 1 {
		return handshake.Admission{}, errNotUsable
	}
	profile := ac.Result.Profiles[0]
	c.mu.Lock()
	cr := c.creds[ac.Grant.ID]
	if cr == nil || cr.revoked || c.closed {
		c.mu.Unlock()
		return handshake.Admission{}, errNotUsable
	}
	now := c.now()
	var superseded *session
	switch cr.role {
	case wire.RoleProducer:
		cr.pruneLocked(now)
		if len(cr.admissions) >= producerAdmissions {
			retry := cr.admissions[0].Add(admissionWindow).Sub(now)
			c.mu.Unlock()
			return busy(retry)
		}
		superseded = cr.live(profile)
		if superseded != nil {
			delete(cr.sessions, superseded)
		}
		cr.admissions = append(cr.admissions, now)
		// 0047 row LP4: the instance opened a CSSA session.
		st := c.cutoverLocked(cr.managed)
		if st.newest == cr.id {
			st.current = true
		}
		st.last = true
	case wire.RoleReader:
		if len(cr.sessions) >= readerSessions {
			c.mu.Unlock()
			return busy(readerRetry)
		}
	case wire.RoleControl:
		if len(cr.sessions) >= controlSessions {
			c.mu.Unlock()
			return busy(readerRetry)
		}
	default:
		c.mu.Unlock()
		return handshake.Admission{}, errNotUsable
	}
	s := &session{id: ac.SessionID, cred: cr, role: cr.role, profile: profile, instance: ext.InstanceID,
		interval: ext.Interval, peerPID: cn.peerPID, conn: cn, lastSeen: now}
	cr.sessions[s] = struct{}{}
	if ext.InstanceID != "" {
		if cr.instances == nil {
			cr.instances = map[string]bool{}
		}
		cr.instances[ext.InstanceID] = true
	}
	cn.sess = s
	if limit, ok := idleLimit[s.role]; ok {
		// Rows A39 and A40: the idle timer exists before the auth result is
		// written, so the session's clock starts at its admission.
		cn.lastFrame.Store(now.UnixNano())
		cn.idleAfter = limit
		cn.idle = c.clock.NewTimer(limit)
	}
	gen := c.generation
	c.mu.Unlock()
	if superseded != nil {
		c.supersede(superseded, ext.InstanceID)
	}
	body, err := jsonv2.Marshal(wire.AuthResult{SessionID: ac.SessionID, Generation: gen, Limits: limitsFor(s)})
	if err != nil {
		return handshake.Admission{}, err
	}
	return handshake.Admission{Result: body}, nil
}

// idleLimit is each role's idle limit: a reader's 30 s (row A39), a control
// session's 60 s (row A40). Producer sessions have none (row D11).
var idleLimit = map[wire.Role]time.Duration{wire.RoleReader: readerIdle, wire.RoleControl: controlIdle}

// supersede is A10's newest-wins: the older session of the credential and
// profile is sent cssa.closing with reason superseded and closed, on a
// goroutine the connection group counts, which Authorize does not wait for
// (row A38); and cssa.session.superseded is emitted, sameInstance false when
// the bound instanceId differs. Authorize runs in a counted connection's
// goroutine, so the group is above zero for the Add.
func (c *Collector) supersede(old *session, instance string) {
	c.connWG.Add(1)
	go func() {
		defer c.connWG.Done()
		old.conn.closeWith(reasonSuperseded)
	}()
	payload, err := jsonv2.Marshal(wire.SessionSuperseded{ManagedServer: old.cred.managed, Profile: old.profile,
		SameInstance: old.instance == instance})
	if err != nil {
		return
	}
	rec := cssa.Record{Time: c.now(), Scope: cssa.Scope{Name: "cssa.collect"}, Kind: cssa.KindEvent,
		Event: &cssa.EventBody{Name: wire.EventSessionSuperseded, Payload: jsontext.Value(payload)}}
	if err := c.e.Emit(context.Background(), rec); err != nil {
		c.log.Debug("cssa collect: superseded event", "err", err)
	}
}

// busy is the post-proof 3001 refusal with retryAfterMs (A.9 step 5).
func busy(retry time.Duration) (handshake.Admission, error) {
	ms := int(retry / time.Millisecond)
	if ms < 1 {
		ms = 1
	}
	data, err := jsonv2.Marshal(wire.ErrorData{Reason: wire.CodeName(cssa.CodeBusy), RetryAfterMs: ms})
	if err != nil {
		return handshake.Admission{}, err
	}
	return handshake.Admission{Refusal: &handshake.Refusal{Code: int(cssa.CodeBusy), Message: wire.CodeName(cssa.CodeBusy), Data: data}}, nil
}

// limitsFor is the session's AuthResult limits (A.4): heartbeatSeconds is the
// accepted interval on a producer default session and 0 on any other (row
// W14).
func limitsFor(s *session) wire.Limits {
	l := wire.Limits{MaxFrameBytes: frameBytes, MaxBatchRecords: maxBatchRecords, MaxRecordBytes: cssa.MaxRecordBytes,
		DedupWindowRecords: dedupWindow, MaxOutboxRecords: maxOutboxRecords, MaxOutboxBytes: maxOutboxBytes}
	if s.role == wire.RoleProducer && s.profile == wire.ProfileDefault {
		l.HeartbeatSeconds = s.interval
	}
	return l
}

// ingressFor is the managed server's ingress, opened at its first need (row
// S31): the collector holds one per managed server across its sessions and
// instances.
func (c *Collector) ingressFor(managed string) (*cssa.Ingress, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if in := c.ingresses[managed]; in != nil {
		return in, nil
	}
	if c.closed {
		return nil, ErrClosed
	}
	in, err := c.e.OpenIngress(core.Mint(), managed)
	if err != nil {
		return nil, err
	}
	c.ingresses[managed] = in
	c.sources[managed] = in
	return in, nil
}

// runFile is reader.json's and control.json's content (section 7).
type runFile struct {
	CredentialID string `json:"credentialId"`
	Secret       string `json:"secret"`
}

// writeRunFiles mints the reader and control credentials of this collector
// process and writes them, each created 0600 with O_CREAT|O_EXCL (a
// user-private DACL on Windows) inside a private run directory, before the
// endpoint accepts (row A20). An existing file, or a run directory that is
// not private, fails closed; nothing is chmod-ed after a write.
func (c *Collector) writeRunFiles() error {
	dir := c.runDir()
	if err := ensureRunDir(dir); err != nil {
		return fmt.Errorf("collect: run directory: %w", err)
	}
	for _, f := range []struct {
		name string
		role wire.Role
	}{{"reader.json", wire.RoleReader}, {"control.json", wire.RoleControl}} {
		id, secret, err := mintKey()
		if err != nil {
			c.removeRunFiles()
			return err
		}
		body, err := jsonv2.Marshal(runFile{CredentialID: id, Secret: secret})
		if err != nil {
			c.removeRunFiles()
			return err
		}
		path := filepath.Join(dir, f.name)
		if err := createPrivate(path, body, c.onCreate); err != nil {
			c.removeRunFiles()
			return fmt.Errorf("collect: %s: %w", f.name, err)
		}
		c.mu.Lock()
		c.runFiles = append(c.runFiles, path)
		c.creds[id] = &credential{id: id, secret: secret, role: f.role, sessions: map[*session]struct{}{}}
		c.mu.Unlock()
	}
	return nil
}

// removeRunFiles removes the run files this collector created, when its
// start is refused after them; their credentials leave the table.
func (c *Collector) removeRunFiles() {
	c.mu.Lock()
	files := c.runFiles
	c.runFiles = nil
	for id, cr := range c.creds {
		if cr.role != wire.RoleProducer {
			delete(c.creds, id)
		}
	}
	c.mu.Unlock()
	for _, p := range files {
		discard(os.Remove(p))
	}
}
