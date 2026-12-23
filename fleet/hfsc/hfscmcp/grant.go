package hfscmcp

import (
	"context"
	"encoding/json"
	"time"

	"github.com/maccavelli/go-mcp-lib/mcp"

	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc"
	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc/remote"
)

// grant is the object the broker sends in params _meta (Appendix A.3).
type grant struct {
	ID        string `json:"grantId"`
	Secret    string `json:"secret"`
	ExpiresAt string `json:"expiresAt"`
}

// errMalformedGrant is a grant present in the call but not well formed, under
// a broker endpoint: the failure of row A8, never the inline path (row G69).
var errMalformedGrant = &hfsc.Error{Op: opDeliver, Code: hfsc.CodeUnavailable, Err: hfsc.ErrUnavailable}

// grantFrom reads the call's grant through go-mcp-lib's RedactedMeta, which
// answers only in a handler's context (row G8). It returns the grant only when
// it is well formed: a JSON object whose three members are non-empty strings,
// with expiresAt in RFC 3339 (row G69). The value is never logged or kept.
func grantFrom(ctx context.Context) (grant, bool) {
	raw, ok := mcp.RedactedMeta(ctx, grantKey)
	if !ok {
		return grant{}, false
	}
	var g grant
	if err := json.Unmarshal(raw, &g); err != nil || g.ID == "" || g.Secret == "" || g.ExpiresAt == "" {
		return grant{}, false
	}
	if _, err := time.Parse(time.RFC3339, g.ExpiresAt); err != nil {
		return grant{}, false
	}
	return g, true
}

// grantSent reports whether the call carries the grant key at all, well
// formed or not (row G69).
func grantSent(ctx context.Context) bool {
	_, ok := mcp.RedactedMeta(ctx, grantKey)
	return ok
}

// remoteGrant converts a well-formed grant for remote.Dial. An expiry that
// does not parse is an error, never the zero time (row G69).
func (g grant) remoteGrant() (remote.Grant, error) {
	at, err := time.Parse(time.RFC3339, g.ExpiresAt)
	if err != nil {
		return remote.Grant{}, err
	}
	return remote.Grant{ID: g.ID, Secret: g.Secret, ExpiresAt: at}, nil
}
