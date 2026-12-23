package hfscmcp

import (
	"errors"
	"fmt"
	"strings"
	"time"

	jsonv2 "encoding/json/v2"

	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc"
	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc/wire"
)

// manifest is Appendix A.4's manifest. It never lists the parts one by one:
// partTemplate and partCount name them (row M4).
type manifest struct {
	ManifestVersion int                 `json:"manifestVersion"`
	URI             string              `json:"uri"`
	Descriptor      wire.WireDescriptor `json:"descriptor"`
	PartSize        int64               `json:"partSize"`
	PartCount       int64               `json:"partCount"`
	PartTemplate    string              `json:"partTemplate"`
	ExpiresAt       string              `json:"expiresAt"`
}

func stamp(t time.Time) string { return t.UTC().Truncate(time.Second).Format(time.RFC3339) }

func wireDescriptor(d hfsc.Descriptor) wire.WireDescriptor {
	return wire.WireDescriptor{MediaType: d.MediaType, Digest: string(d.Digest), Size: d.Size, Name: d.Name,
		Class: d.Class, CreatedAt: stamp(d.CreatedAt), ExpiresAt: stamp(d.ExpiresAt), Width: int64(d.Width),
		Height: int64(d.Height), DurationMs: d.Duration.Milliseconds(), Pages: int64(d.Pages), Codec: d.Codec,
		Charset: d.Charset, DerivedFrom: string(d.DerivedFrom), Exports: d.Exports, Annotations: d.Annotations}
}

func partCount(size, partSize int64) int64 { return (size + partSize - 1) / partSize }

func newManifest(uri string, d hfsc.Descriptor, partSize int64) manifest {
	return manifest{ManifestVersion: 1, URI: uri, Descriptor: wireDescriptor(d), PartSize: partSize,
		PartCount: partCount(d.Size, partSize), PartTemplate: uri + "/parts/{index}", ExpiresAt: stamp(d.ExpiresAt)}
}

func (m manifest) encode() (string, error) {
	b, err := jsonv2.Marshal(m)
	return string(b), err
}

// parseManifest reads a manifest strictly: no unknown or duplicate member,
// version 1, an HFSC object URI, a part size the engine records (a power of
// two from 64 KiB to 8 MiB), the part count that size gives, the part
// template of that URI, and RFC 3339 UTC times.
func parseManifest(data []byte) (*manifest, error) {
	var m manifest
	if err := jsonv2.Unmarshal(data, &m, jsonv2.RejectUnknownMembers(true)); err != nil {
		return nil, err
	}
	switch {
	case m.ManifestVersion != 1:
		return nil, fmt.Errorf("hfscmcp: manifest version %d", m.ManifestVersion)
	case !manifestURI(m.URI):
		return nil, errors.New("hfscmcp: manifest uri is not an HFSC object")
	case m.PartSize < minPartSize || m.PartSize > 8<<20 || m.PartSize&(m.PartSize-1) != 0:
		return nil, fmt.Errorf("hfscmcp: manifest part size %d", m.PartSize)
	case m.Descriptor.Size < 0 || m.Descriptor.Size >= 1<<53:
		return nil, fmt.Errorf("hfscmcp: manifest size %d", m.Descriptor.Size)
	case m.PartCount != partCount(m.Descriptor.Size, m.PartSize):
		return nil, fmt.Errorf("hfscmcp: manifest part count %d", m.PartCount)
	case m.PartTemplate != m.URI+"/parts/{index}":
		return nil, errors.New("hfscmcp: manifest part template")
	case !utcStamp(m.ExpiresAt) || !utcStamp(m.Descriptor.CreatedAt) || !utcStamp(m.Descriptor.ExpiresAt):
		return nil, errors.New("hfscmcp: manifest time")
	case m.Descriptor.MediaType == "" || !strings.HasPrefix(m.Descriptor.Digest, "sha256:"):
		return nil, errors.New("hfscmcp: manifest descriptor")
	}
	return &m, nil
}

func manifestURI(uri string) bool {
	rest, ok := strings.CutPrefix(uri, "mcp://")
	if !ok {
		return false
	}
	authority, path, ok := strings.Cut(rest, "/hfsc/")
	if !ok || authority == "" || strings.Trim(authority, "abcdefghijklmnopqrstuvwxyz0123456789.-") != "" {
		return false
	}
	return isPublicationID(path)
}

func utcStamp(s string) bool {
	t, err := time.Parse(time.RFC3339, s)
	return err == nil && strings.HasSuffix(s, "Z") && t.Format(time.RFC3339) == s
}
