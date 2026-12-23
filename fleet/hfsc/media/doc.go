// Package media validates, probes and derives the media hfsc stores (0044
// MADR section 11). It implements hfsc.Validator and hfsc.Deriver; hfsc never
// imports it, and a host wires both through hfsc.Options, as Default returns
// them.
//
// The Validator checks a declared type against the class allowlist and the
// sniff-compatibility table of section 11, reading the staged object through
// the io.ReaderAt the engine gives it. Probes fill the descriptor's width,
// height, duration, codec, pages and charset; a probe failure leaves its
// field absent and never fails storage. The image deriver makes upright,
// scaled JPEG or PNG views of still images. Video is stored, probed and
// linked; a model sees it only through a registered video deriver, whose
// contract CheckVideoDeriver tests.
package media
