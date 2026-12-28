package cssatest

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"net"
	"slices"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/core"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/query"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/wire"
	"github.com/maccavelli/mcp-server-magictools/fleet/internal/frame"
	"github.com/maccavelli/mcp-server-magictools/fleet/internal/handshake"
	"github.com/maccavelli/mcp-server-magictools/fleet/internal/ipc"
)

// FakeSource is the managed-server name a FakeCollector files records under.
const FakeSource = "fake"

// Collector is a fake CSSA collector for a producer's tests: a real endpoint
// (fleet/internal/ipc, under the test's temporary directory) that runs A.9
// for one producer credential it mints, acknowledges every catalog put,
// export and log append, keeps each record once per instance, channel and
// seq (a replay is a duplicate), and injects faults on request: Kill closes
// every session, Busy answers the next requests 3001, Refuse closes new
// connections at accept. Run hands what it kept to Check.
type Collector struct {
	t     testing.TB
	ln    *ipc.Listener
	proto handshake.Protocol
	id    string
	key   []byte

	mu       sync.Mutex
	conns    map[net.Conn]struct{}
	busy     int
	refuse   bool
	records  []query.StoredRecord
	seen     map[string]bool
	descs    []cssa.DescriptorID
	position map[string]uint64
	changed  chan struct{}
	wg       sync.WaitGroup
	// templates is a scratch engine's stores, never run: its catalog holds
	// the fleet templates every catalog starts with.
	templates *core.Stores
	// opened counts sessions past the handshake; busied counts 3001 answers.
	opened, busied int
}

// Sessions is the number of sessions opened so far: a producer that
// reconnected after Kill has opened more.
func (c *Collector) Sessions() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.opened
}

// BusyAnswers is the number of requests answered 3001 so far.
func (c *Collector) BusyAnswers() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.busied
}

// NewCollector starts a fake collector; the test's cleanup stops it.
func NewCollector(t testing.TB) *Collector {
	t.Helper()
	idb := make([]byte, 16)
	key := make([]byte, 32)
	if _, err := rand.Read(idb); err != nil {
		t.Fatal(err)
	}
	if _, err := rand.Read(key); err != nil {
		t.Fatal(err)
	}
	c := &Collector{t: t, id: hex.EncodeToString(idb), key: key, conns: map[net.Conn]struct{}{}, seen: map[string]bool{},
		position: map[string]uint64{}, changed: make(chan struct{})}
	scratch, err := cssa.New(cssa.Options{Namespace: kitName, Service: cssa.Source{ServiceName: kitName, ServiceVersion: "0"},
		Root: t.TempDir(), Clock: NewClock(time.Unix(0, 0).UTC())})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { discard(scratch.Close()) })
	c.templates = scratch.Stores(core.Mint())
	p, err := wire.CSSAProtocol()
	if err != nil {
		t.Fatal(err)
	}
	p.Authorize = c.authorize
	c.proto = p
	ln, err := ipc.Listen(ipc.Config{Dir: t.TempDir(), Namespace: kitName, Instance: hex.EncodeToString(idb[:8]),
		Admission: ipc.Admission{Slots: 16, Queue: 64, QueueWait: 10 * time.Second},
		Ceilings:  frame.Ceilings{PreAuth: preAuthFrame, Authed: cssaFrame}, FirstFrame: 2 * time.Second, Handshake: 10 * time.Second,
		EndpointName: "cssa"})
	if err != nil {
		t.Fatal(err)
	}
	c.ln = ln
	c.wg.Add(1)
	go c.serve()
	t.Cleanup(c.close)
	return c
}

// Endpoint is the endpoint a producer dials (MCP_CSSA_ENDPOINT).
func (c *Collector) Endpoint() string { return c.ln.Addr() }

// Credential is the producer credential the collector admits.
func (c *Collector) Credential() cssa.Credential {
	cred, err := cssa.ParseCredential(c.id + "." + base64.RawURLEncoding.EncodeToString(c.key))
	if err != nil {
		c.t.Fatal(err)
	}
	return cred
}

// ExporterOptions is a producer's options for this collector, with a log
// session at initial when logs is true.
func (c *Collector) ExporterOptions(logs bool, initial cssa.LogExportOptions) *cssa.ExporterOptions {
	o := &cssa.ExporterOptions{Endpoint: c.Endpoint(), Credential: c.Credential(), ExpectedInterval: 10 * time.Second}
	if logs {
		o.Logs = &initial
	}
	return o
}

// Kill closes every session from the collector's side (a fault).
func (c *Collector) Kill() {
	c.mu.Lock()
	conns := make([]net.Conn, 0, len(c.conns))
	for nc := range c.conns {
		conns = append(conns, nc)
	}
	c.mu.Unlock()
	for _, nc := range conns {
		discard(nc.Close())
	}
}

// Busy answers the next n requests after the handshake with 3001 and a
// retryAfterMs of 1 (a fault).
func (c *Collector) Busy(n int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.busy = n
}

// Refuse closes every new connection at accept while on (a fault).
func (c *Collector) Refuse(on bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.refuse = on
}

// Changed returns a channel closed at the next record kept or session
// change, so a test can wait for an event without a timed wait.
func (c *Collector) Changed() <-chan struct{} {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.changed
}

func (c *Collector) changedLocked() {
	close(c.changed)
	c.changed = make(chan struct{})
}

// Records returns a copy of the records kept, in arrival order.
func (c *Collector) Records() []query.StoredRecord {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]query.StoredRecord(nil), c.records...)
}

// Run is what the collector kept, as a Run for Check: the records under
// FakeSource and the descriptors registered for them: the producer's catalog
// puts, and CSSA's fleet templates (its own self-metrics), which every
// catalog holds without a put, as a real collector's ingress does.
func (c *Collector) Run() Run {
	c.mu.Lock()
	defer c.mu.Unlock()
	descs := append([]cssa.DescriptorID(nil), c.descs...)
	for _, r := range c.records {
		if r.Metric == nil || slices.Contains(descs, r.Metric.DescriptorID) {
			continue
		}
		if _, _, ok := c.templates.Descriptor(string(r.Metric.DescriptorID)); ok {
			descs = append(descs, r.Metric.DescriptorID)
		}
	}
	return Run{Records: append([]query.StoredRecord(nil), c.records...),
		Descriptors: map[string][]cssa.DescriptorID{FakeSource: descs}}
}

func (c *Collector) close() {
	discard(c.ln.Close())
	c.Kill()
	c.wg.Wait()
}

func (c *Collector) lookup(id string) (handshake.Grant, bool) {
	if id != c.id {
		return handshake.Grant{}, false
	}
	return handshake.Grant{ID: id, Secret: base64.RawURLEncoding.EncodeToString(c.key),
		Ext: wire.CredentialEntry{Role: wire.RoleProducer, LogsAllowed: true}}, true
}

// authorize admits the session with A.4's limits; a log session declares no
// heartbeat (row W14).
func (c *Collector) authorize(ac handshake.AuthContext) (handshake.Admission, error) {
	lim := wire.Limits{MaxFrameBytes: cssaFrame, MaxBatchRecords: 256, MaxRecordBytes: cssa.MaxRecordBytes, DedupWindowRecords: 8192,
		MaxOutboxRecords: 4096, MaxOutboxBytes: 2 << 20}
	if ext, ok := ac.Hello.Ext.(wire.HelloExt); ok && len(ac.Result.Profiles) == 1 && ac.Result.Profiles[0] == wire.ProfileDefault {
		lim.HeartbeatSeconds = ext.Interval
	}
	b, err := jsonv2.Marshal(wire.AuthResult{SessionID: hex.EncodeToString(c.key[:16]), Generation: hex.EncodeToString(c.key[16:]), Limits: lim})
	return handshake.Admission{Result: b}, err
}

func (c *Collector) serve() {
	defer c.wg.Done()
	for {
		nc, err := c.ln.Accept()
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				return
			}
			continue
		}
		c.mu.Lock()
		refuse := c.refuse
		if !refuse {
			c.conns[nc] = struct{}{}
		}
		c.mu.Unlock()
		if refuse {
			discard(nc.Close())
			continue
		}
		c.wg.Add(1)
		go c.session(nc)
	}
}

// session runs one connection: the handshake, then requests until it ends.
func (c *Collector) session(nc net.Conn) {
	defer c.wg.Done()
	defer func() {
		discard(nc.Close())
		c.mu.Lock()
		delete(c.conns, nc)
		c.changedLocked()
		c.mu.Unlock()
	}()
	codec := c.ln.NewCodec()
	m := handshake.NewMachine(c.proto, c.lookup, nil)
	m.Accept(time.Now())
	var instance string
	for replies := 0; replies < 2; replies++ {
		body, err := codec.Read(nc)
		if err != nil {
			return
		}
		var env struct {
			Method string           `json:"method"`
			Params wire.HelloParams `json:"params"`
		}
		if jsonv2.Unmarshal(body, &env, jsonv2.RejectUnknownMembers(false)) == nil && env.Method == wire.MethodHello && len(env.Params.Profiles) == 1 {
			instance = env.Params.InstanceID
		}
		reply, closeConn, err := m.Frame(time.Now(), body)
		if reply != nil {
			if codec.Write(nc, reply) != nil {
				return
			}
		}
		if closeConn || err != nil || reply == nil {
			return
		}
	}
	c.ln.Release(nc)
	codec.SetAuthenticated(true)
	c.mu.Lock()
	c.opened++
	c.changedLocked()
	c.mu.Unlock()
	for {
		body, err := codec.Read(nc)
		if err != nil {
			return
		}
		reply, ok := c.handle(instance, body)
		if !ok {
			return
		}
		if reply != nil && codec.Write(nc, reply) != nil {
			return
		}
	}
}

// handle answers one request; a notification gets no reply. It reports
// false to close the session.
func (c *Collector) handle(instance string, body []byte) ([]byte, bool) {
	var env struct {
		ID     jsontext.Value `json:"id"`
		Method string         `json:"method"`
		Params jsontext.Value `json:"params"`
	}
	if err := jsonv2.Unmarshal(body, &env); err != nil || env.Method == "" {
		return nil, false
	}
	if len(env.ID) == 0 {
		return nil, env.Method == wire.MethodHeartbeat
	}
	reply := func(result any, code int) ([]byte, bool) {
		out := map[string]any{jsonrpcMember: jsonrpcVersion, "id": env.ID}
		if code != 0 {
			out["error"] = map[string]any{"code": code, "message": wire.CodeName(cssa.Code(code)),
				"data": wire.ErrorData{Reason: wire.CodeName(cssa.Code(code)), RetryAfterMs: 1}}
		} else {
			out["result"] = result
		}
		b, err := jsonv2.Marshal(out)
		return b, err == nil
	}
	c.mu.Lock()
	if c.busy > 0 {
		c.busy--
		c.busied++
		c.mu.Unlock()
		return reply(nil, int(cssa.CodeBusy))
	}
	c.mu.Unlock()
	switch env.Method {
	case wire.MethodCatalogPut:
		var p wire.CatalogPutParams
		if jsonv2.Unmarshal(env.Params, &p) != nil {
			return nil, false
		}
		c.mu.Lock()
		for _, d := range p.Descriptors {
			c.descs = append(c.descs, d.ID)
		}
		c.mu.Unlock()
		canon, err := wire.Canonical(env.Params)
		if err != nil {
			return nil, false
		}
		sum := sha256.Sum256(canon)
		return reply(wire.CatalogPutResult{CatalogHash: hex.EncodeToString(sum[:])}, 0)
	case wire.MethodExport:
		var p wire.ExportParams
		if jsonv2.Unmarshal(env.Params, &p) != nil {
			return nil, false
		}
		res := c.keep(wire.ProfileDefault, instance, p.Records, nil, 0)
		return reply(res, 0)
	case wire.MethodLogsAppend:
		var p wire.LogsAppendParams
		if jsonv2.Unmarshal(env.Params, &p) != nil {
			return nil, false
		}
		res := c.keep(wire.ProfileLogs, instance, nil, &p, p.FirstSeq)
		return reply(wire.LogsAppendResult(res), 0)
	}
	return reply(nil, int(cssa.CodeForbidden))
}

// keep files a batch's records once per instance, channel and seq and
// returns its dispositions: every new seq accepted, every repeat a
// duplicate.
func (c *Collector) keep(channel, instance string, recs []cssa.Record, logs *wire.LogsAppendParams, first uint64) wire.ExportResult {
	res := wire.ExportResult{Generation: hex.EncodeToString(c.key[16:]), Accepted: []wire.SeqRange{}, Duplicates: []wire.SeqRange{},
		Rejected: []wire.Rejection{}, Durability: "volatile"}
	ch := query.ChannelDefault
	if channel == wire.ProfileLogs {
		ch = query.ChannelLogs
		for i, e := range logs.Records {
			scope := cssa.Scope{}
			if e.Scope >= 0 && e.Scope < len(logs.Scopes) {
				scope = logs.Scopes[e.Scope]
			}
			recs = append(recs, cssa.Record{Seq: first + uint64(i), Time: e.Time, Scope: scope, Kind: cssa.KindLog,
				Attributes: e.Attributes, TraceID: e.TraceID, SpanID: e.SpanID,
				Log: &cssa.LogBody{SeverityNumber: e.SeverityNumber, SeverityText: e.SeverityText, Body: e.Body}})
		}
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, r := range recs {
		key := instance + "/" + ch + "/" + strconv.FormatUint(r.Seq, 10)
		rng := wire.SeqRange{r.Seq, r.Seq}
		if c.seen[key] {
			res.Duplicates = append(res.Duplicates, rng)
			continue
		}
		c.seen[key] = true
		res.Accepted = append(res.Accepted, rng)
		seq := r.Seq
		c.records = append(c.records, query.StoredRecord{Record: r, Seq: &seq, ManagedServer: FakeSource, InstanceID: instance,
			Channel: ch, Position: c.position[ch]})
		c.position[ch]++
	}
	c.changedLocked()
	return res
}
