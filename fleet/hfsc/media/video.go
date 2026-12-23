package media

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"

	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc"
)

// The presets a registered video deriver lists for the video class (section
// 11, row P7).
const (
	PresetKeyframes4   = "keyframes-4"
	PresetKeyframes9   = "keyframes-9"
	PresetContactSheet = "contact-sheet"
)

// VideoPresets returns the presets every registered video deriver lists.
func VideoPresets() []string {
	return []string{PresetKeyframes4, PresetKeyframes9, PresetContactSheet}
}

// maxContractView bounds what the contract check reads of one view.
const maxContractView = 64 << 20

// CheckVideoDeriver is the contract a registered video deriver meets (section
// 11, row P7): media ships it, not an implementation. A video deriver is an
// hfsc.Deriver, an opt-in external process under the 0010 record; it lists
// the three video presets for the video class, and for each its output is an
// image: an IngestSpec whose media type is on the image allowlist and whose
// bytes sniff as that type. src is a video publication's object.
func CheckVideoDeriver(ctx context.Context, d hfsc.Deriver, src hfsc.Object) error {
	listed := d.Presets(hfsc.ClassVideo)
	var images []string
	for _, p := range hfsc.DefaultPolicies() {
		if p.Class == hfsc.ClassImage {
			images = p.AllowTypes
		}
	}
	for _, preset := range VideoPresets() {
		if !slices.Contains(listed, preset) {
			return fmt.Errorf("media: video deriver does not list %q", preset)
		}
		if err := checkVideoView(ctx, d, src, preset, images); err != nil {
			return fmt.Errorf("media: video deriver preset %q: %w", preset, err)
		}
	}
	return nil
}

func checkVideoView(ctx context.Context, d hfsc.Deriver, src hfsc.Object, preset string, images []string) error {
	rc, spec, err := d.Derive(ctx, src, preset)
	if err != nil {
		return err
	}
	b, rerr := io.ReadAll(io.LimitReader(rc, maxContractView))
	if err := errors.Join(rerr, rc.Close()); err != nil {
		return err
	}
	ess := essence(spec.MediaType)
	if !slices.Contains(images, ess) {
		return fmt.Errorf("output type %q is not an image", ess)
	}
	if got := essence(http.DetectContentType(b)); got != ess {
		return fmt.Errorf("output declared %q sniffs as %q", ess, got)
	}
	return nil
}
