package collect

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	jsonv2 "encoding/json/v2"
	"errors"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/core"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/wire"
)

// JSON-RPC's own codes for malformed traffic (section 6).
const (
	codeInvalidRequest = -32600
	codeMethodNotFound = -32601
)

// roleMethods are the methods each role and profile may call (section 7; A.9
// step 6; rows A6, W10): a producer's default session catalogs and exports,
// its log session appends logs, a reader reads, a control session sets
// levels. Any other CSSA method is 3009.
var roleMethods = map[wire.Role]map[string][]string{
	wire.RoleProducer: {
		wire.ProfileDefault: {wire.MethodCatalogPut, wire.MethodExport},
		wire.ProfileLogs:    {wire.MethodLogsAppend},
	},
	wire.RoleReader: {
		wire.ProfileDefault: {wire.MethodSnapshotGet, wire.MethodRecordsRead, wire.MethodSeriesRead, wire.MethodSubscribe,
			wire.MethodUnsubscribe},
	},
	wire.RoleControl: {
		wire.ProfileDefault: {wire.MethodControlSetLevel},
	},
}

// cssaMethods are section 6's method names; any other is -32601.
var cssaMethods = []string{wire.MethodHello, wire.MethodAuth, wire.MethodCatalogPut, wire.MethodExport, wire.MethodHeartbeat,
	wire.MethodSnapshotGet, wire.MethodRecordsRead, wire.MethodSeriesRead, wire.MethodSubscribe, wire.MethodUnsubscribe,
	wire.MethodChanged, wire.MethodClosing, wire.MethodLogsAppend, wire.MethodLogsSetLevel, wire.MethodControlSetLevel}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// allowed reports whether the session's role and profile, both from the
// credential table and the selection, may call method (rows A6, W10).
func allowed(s *session, method string) bool {
	return contains(roleMethods[s.role][s.profile], method)
}

// cssaError is an A.5 error reply.
func cssaError(code cssa.Code, path string) *rpcError {
	data, err := jsonv2.Marshal(wire.ErrorData{Reason: wire.CodeName(code), Path: path})
	if err != nil {
		data = nil
	}
	return &rpcError{Code: int(code), Message: wire.CodeName(code), Data: data}
}

// codeOf is an engine error's A.5 code, 3005 when it carries none.
func codeOf(err error) cssa.Code {
	var ce *cssa.Error
	if errors.As(err, &ce) {
		return ce.Code
	}
	return cssa.CodeInvalidRecord
}

// handle answers one post-authentication frame. It returns false once the
// connection is closed.
func (cn *conn) handle(body []byte) bool {
	req, err := parseRequest(body)
	switch {
	case errors.Is(err, errBatch):
		// No batches (section 6): -32600, and A.9 step 6's close.
		cn.reply(nil, nil, &rpcError{Code: codeInvalidRequest, Message: "invalid request: a batch"})
		cn.close(reasonMalformed)
		return false
	case errors.Is(err, errBadID):
		return cn.reply(nil, nil, &rpcError{Code: codeInvalidRequest, Message: "invalid request: the id is not a string of 1 to 64 bytes"})
	case err != nil:
		cn.close(reasonMalformed)
		return false
	}
	if req.id == nil {
		return cn.notification(req)
	}
	s := cn.sess
	switch {
	case req.method == wire.MethodHello || req.method == wire.MethodAuth:
		cn.close(reasonMalformed) // A.9 step 6: hello or auth again closes
		return false
	case !contains(cssaMethods, req.method):
		return cn.reply(req.id, nil, &rpcError{Code: codeMethodNotFound, Message: "method not found"})
	case !allowed(s, req.method):
		return cn.reply(req.id, nil, cssaError(cssa.CodeForbidden, ""))
	}
	switch req.method {
	case wire.MethodCatalogPut:
		return cn.catalogPut(req)
	case wire.MethodExport:
		return cn.export(req)
	case wire.MethodControlSetLevel:
		// 0047's dial function is LV1's (CS3); a collect whose host supplied
		// none answers 3010 (A.5).
		return cn.reply(req.id, nil, cssaError(cssa.CodeUnavailable, ""))
	}
	// The read methods and cssa.logs.append are pass 4's handlers (the PLAN's
	// Deviation 9); until then they answer 3010.
	return cn.reply(req.id, nil, cssaError(cssa.CodeUnavailable, ""))
}

// notification handles a client notification (row W2; A.9 step 6): only
// cssa.heartbeat on a producer's default session is processed; any other
// closes the connection.
func (cn *conn) notification(req request) bool {
	s := cn.sess
	if req.method != wire.MethodHeartbeat || s.role != wire.RoleProducer || s.profile != wire.ProfileDefault {
		cn.close(reasonMalformed)
		return false
	}
	var p wire.HeartbeatParams
	if decodeParams(req.params, &p) != nil {
		cn.close(reasonMalformed)
		return false
	}
	c := cn.c
	c.mu.Lock()
	defer c.mu.Unlock()
	if p.InstanceID != s.instance {
		// Row A4: a heartbeat with another instanceId is rejected: not
		// applied, counted.
		s.rejectedHeartbeats++
		return true
	}
	s.lastSeen = c.now()
	return true
}

// catalogPut is cssa.catalog.put on a producer's default session: the
// catalog put through the managed server's ingress, as the bound instance
// (rows S31, D26). The catalogHash is SHA-256 over the params' canonical form
// (section 6).
func (cn *conn) catalogPut(req request) bool {
	var p wire.CatalogPutParams
	if decodeParams(req.params, &p) != nil {
		cn.close(reasonMalformed)
		return false
	}
	s := cn.sess
	in, err := cn.c.ingressFor(s.cred.managed)
	if err != nil {
		return cn.reply(req.id, nil, cssaError(codeOf(err), ""))
	}
	cat := cssa.Catalog{Descriptors: p.Descriptors, EventSchemas: p.EventSchemas, StateSchemas: p.StateSchemas, Manifests: p.Manifests}
	if err := in.PutCatalog(context.Background(), s.instance, cat); err != nil {
		return cn.reply(req.id, nil, cssaError(codeOf(err), ""))
	}
	canon, err := wire.Canonical(req.params)
	if err != nil {
		return cn.reply(req.id, nil, cssaError(cssa.CodeInvalidRecord, ""))
	}
	sum := sha256.Sum256(canon)
	return cn.reply(req.id, wire.CatalogPutResult{CatalogHash: hex.EncodeToString(sum[:])}, nil)
}

// export is cssa.export on a producer's default session (rows A3, A4, W10):
// the batch's source must carry the instanceId bound at hello; its
// serviceName is a claim only, and each record is stored as the managed
// server the credential names. A log record is refused 3009: a default
// session accepts no log records. Dedup, gaps and the batch limits are pass
// 4's (the PLAN's Deviation 9).
func (cn *conn) export(req request) bool {
	var p wire.ExportParams
	if decodeParams(req.params, &p) != nil {
		cn.close(reasonMalformed)
		return false
	}
	s := cn.sess
	c := cn.c
	if p.Source.InstanceID != s.instance {
		return cn.reply(req.id, nil, cssaError(cssa.CodeInvalidRecord, "/source/instanceId"))
	}
	c.mu.Lock()
	s.claim = p.Source.ServiceName
	s.lastSeen = c.now()
	gen := c.generation
	c.mu.Unlock()
	in, err := c.ingressFor(s.cred.managed)
	if err != nil {
		return cn.reply(req.id, nil, cssaError(codeOf(err), ""))
	}
	res := wire.ExportResult{Generation: gen, Accepted: []wire.SeqRange{}, Duplicates: []wire.SeqRange{},
		Rejected: []wire.Rejection{}, Durability: "volatile"}
	for _, r := range p.Records {
		if r.Kind == cssa.KindLog {
			res.Rejected = append(res.Rejected, wire.Rejection{Seq: r.Seq, Reason: wire.CodeName(cssa.CodeForbidden)})
			continue
		}
		chk, err := in.Check(r)
		if err == nil {
			err = in.Store(chk, cssa.Stamp{Channel: core.ChannelDefault, InstanceID: s.instance, Seq: r.Seq, Observed: c.now()})
		}
		if err != nil {
			res.Rejected = append(res.Rejected, wire.Rejection{Seq: r.Seq, Reason: wire.CodeName(codeOf(err))})
			continue
		}
		res.Accepted = addSeq(res.Accepted, r.Seq)
	}
	return cn.reply(req.id, res, nil)
}

// addSeq adds seq to compressed ranges, extending the last one when seq
// follows it.
func addSeq(rs []wire.SeqRange, seq uint64) []wire.SeqRange {
	if n := len(rs); n > 0 && rs[n-1][1]+1 == seq {
		rs[n-1][1] = seq
		return rs
	}
	return append(rs, wire.SeqRange{seq, seq})
}
