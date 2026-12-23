package media

import "github.com/maccavelli/mcp-server-magictools/fleet/hfsc"

// Default returns the validator and the derivers a host passes to hfsc.New
// through Options.Validator and Options.Derivers: the section 11 validator
// and the image deriver. No video deriver is registered by default (row P7).
func Default() (hfsc.Validator, []hfsc.Deriver) {
	return Validator{}, []hfsc.Deriver{ImageDeriver{}}
}
