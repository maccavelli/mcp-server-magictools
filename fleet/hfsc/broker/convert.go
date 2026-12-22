package broker

import (
	"encoding/base64"

	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc"
	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc/wire"
)

func b64(b []byte) string { return base64.StdEncoding.EncodeToString(b) }

func wireDescriptor(d hfsc.Descriptor) wire.WireDescriptor {
	return wire.WireDescriptor{MediaType: d.MediaType, Digest: string(d.Digest), Size: d.Size, Name: d.Name,
		Class: d.Class, CreatedAt: stamp(d.CreatedAt), ExpiresAt: stamp(d.ExpiresAt), Width: int64(d.Width),
		Height: int64(d.Height), DurationMs: d.Duration.Milliseconds(), Pages: int64(d.Pages), Codec: d.Codec,
		Charset: d.Charset, DerivedFrom: string(d.DerivedFrom), Exports: d.Exports, Annotations: d.Annotations}
}

// wireReceipt is a receipt on the wire. Its upload ID is the broker's, the
// one begin returned.
func wireReceipt(r *hfsc.Receipt, uploadID string) wire.WireReceipt {
	return wire.WireReceipt{Publication: string(r.Publication.ID), Descriptor: wireDescriptor(r.Publication.Descriptor),
		UploadID: uploadID, Committed: stamp(r.Committed), Durability: r.Durability, Deduplicated: r.Deduplicated,
		URI: r.URI, ReadMax: r.ReadMax, PartSize: r.PartSize}
}
