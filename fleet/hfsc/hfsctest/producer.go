package hfsctest

import (
	"crypto/rand"
	"encoding/hex"
	"errors"

	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc"
)

// Kind is what a producer fetched.
type Kind string

// The kinds a DuckDuckGo-like producer fetches.
const (
	KindImage Kind = "image"
	KindVideo Kind = "video"
	// KindWatchPage is a video page's HTML, fetched where the user asked for
	// a video: the store's validator refuses it as not_media.
	KindWatchPage Kind = "watch-page"
)

// Mode is the delivery a producer asks for, as hfscmcp.DeliveryPolicy names
// it: "auto" or "link".
type Mode string

// The delivery modes a producer uses.
const (
	ModeAuto Mode = "auto"
	ModeLink Mode = "link"
)

// Fetch is one source a producer fetched.
type Fetch struct {
	Kind      Kind
	Name      string
	MediaType string
	Size      int64 // 0 when the origin did not say
}

// Delivery is what a producer hands hfscmcp.Deliver: the ingest spec and
// the mode.
type Delivery struct {
	Spec hfsc.IngestSpec
	Mode Mode
}

// Producer is a fake producer of images and video, the consumer contract of
// DuckDuckGo's fetch_image and fetch_video (MADR section 15, row P2).
type Producer struct{}

// Plan returns the delivery for one fetch. Under a broker grant the mode is
// always Link: an orchestrated fetch_image or fetch_video never inlines
// (section 10, amending 0035 H18). Standalone it is Auto, which inlines within
// the class InlineMax and links above it to the server's own store (row P5).
// A video declares its size, so the broker can plan spool when it is offered
// (section 6). A watch page is declared as the video asked for; it is the
// store's validator that refuses it, as not_media (row N6).
func (Producer) Plan(f Fetch, granted bool) (Delivery, error) {
	var key [16]byte
	if _, err := rand.Read(key[:]); err != nil {
		return Delivery{}, err
	}
	spec := hfsc.IngestSpec{Name: f.Name, MediaType: f.MediaType, Size: f.Size, OperationKey: hfsc.OperationKey(hex.EncodeToString(key[:]))}
	switch f.Kind {
	case KindImage:
	case KindVideo, KindWatchPage:
		spec.Class = hfsc.ClassVideo
	default:
		return Delivery{}, errors.New("hfsctest: unknown fetch kind " + string(f.Kind))
	}
	mode := ModeAuto
	if granted {
		mode = ModeLink
	}
	return Delivery{Spec: spec, Mode: mode}, nil
}
