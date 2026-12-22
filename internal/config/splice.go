package config

// The configure save's splice: the changed values are written into the original bytes, and every other byte is kept
// (0058-MADR-keep-configure-saves-byte-for-byte-outside-the-changed-keys.md). Row ids in comments are that record's.

import (
	"bytes"
	"fmt"
	"math"
	"reflect"
	"slices"
	"sort"
	"strings"
	"unicode/utf8"

	"gopkg.in/yaml.v3"
)

// The shapes the splice cannot place (S8, N4, N5, N17). A ShapeError names one of them; each has its own name.
const (
	shapeFlowMapping      = "a flow mapping"
	shapeAnchor           = "an anchor"
	shapeAlias            = "an alias"
	shapeBlockScalar      = "a block scalar"
	shapeMultiline        = "a multi-line scalar"
	shapeValueNextLine    = "a value on the line after its key"
	shapeMerge            = "a value inherited through a merge key (<<)"
	shapeDuplicate        = "a duplicated key"
	shapeTag              = "an explicit tag"
	shapeScalarForMapping = "a scalar where a mapping is expected"
	shapeListForMapping   = "a list where a mapping is expected"
	shapeScalarForList    = "a scalar where a list is expected"
	shapeListForScalar    = "a list where a scalar is expected"
	shapeMappingForValue  = "a mapping where a value is expected"
	shapeKeyForm          = "a key not at the start of its line"
)

// ShapeError refuses a save the splice cannot place without touching other bytes (S8). The file is unchanged.
type ShapeError struct {
	Key   string
	Shape string
}

func (e *ShapeError) Error() string {
	return fmt.Sprintf("cannot save %s: it is written as %s, which configure does not edit in place; edit the file by hand",
		e.Key, e.Shape)
}

func shapeErr(key, shape string) error { return &ShapeError{Key: key, Shape: shape} }

// Test seams, nil in production: faultEdits alters the edits before they are applied (S9's test), faultOutput the
// spliced bytes after (N3's test).
var (
	faultEdits  func([]textEdit)
	faultOutput func([]byte) []byte
)

// yaml.v3's short tags for the node kinds the splice reads and writes.
const (
	tagStr  = "!!str"
	tagSeq  = "!!seq"
	tagNull = "!!null"
)

var utf8BOM = []byte{0xEF, 0xBB, 0xBF}

// lineBreaks are the characters yaml.v3 reads as a line break: LF, CR, NEL, LS and PS (N8, N16).
const lineBreaks = "\n\r\u0085\u2028\u2029"

// breakLen is the length of the line break at the start of b, 0 when there is none: CRLF counts as one (N16).
func breakLen(b []byte) int {
	switch {
	case len(b) == 0:
		return 0
	case b[0] == '\r' && len(b) > 1 && b[1] == '\n':
		return 2
	case b[0] == '\n' || b[0] == '\r':
		return 1
	case bytes.HasPrefix(b, []byte("\u0085")):
		return len("\u0085")
	case bytes.HasPrefix(b, []byte("\u2028")), bytes.HasPrefix(b, []byte("\u2029")):
		return len("\u2028")
	}
	return 0
}

// srcLine is one line of the original: [start, end) is its content, eol its ending ("" on a last line without one).
type srcLine struct {
	start, end, next int
	eol              string
}

// source is the original bytes split into lines, as yaml.v3 counts them.
type source struct {
	data  []byte
	lines []srcLine
}

// newSource splits data at every line break yaml.v3 counts, so a node's line and column map to the right bytes (N16).
func newSource(data []byte) *source {
	s := &source{data: data}
	pos := 0
	if bytes.HasPrefix(data, utf8BOM) {
		pos = len(utf8BOM) // yaml.v3 does not count a byte-order mark as a column (F5)
	}
	start := pos
	for pos < len(data) {
		n := breakLen(data[pos:])
		if n == 0 {
			pos++
			continue
		}
		s.lines = append(s.lines, srcLine{start: start, end: pos, next: pos + n, eol: string(data[pos : pos+n])})
		pos += n
		start = pos
	}
	if start < len(data) || len(s.lines) == 0 {
		s.lines = append(s.lines, srcLine{start: start, end: len(data), next: len(data)})
	}
	return s
}

func (s *source) line(n int) (srcLine, error) {
	if n < 1 || n > len(s.lines) {
		return srcLine{}, fmt.Errorf("line %d is outside the file", n)
	}
	return s.lines[n-1], nil
}

// offset converts yaml.v3's 1-based line and character column to a byte offset (N2).
func (s *source) offset(line, column int) (int, error) {
	ln, err := s.line(line)
	if err != nil {
		return 0, err
	}
	pos := ln.start
	for c := 1; c < column; c++ {
		if pos >= ln.end {
			return 0, fmt.Errorf("column %d is past the end of line %d", column, line)
		}
		_, size := utf8.DecodeRune(s.data[pos:ln.end])
		pos += size
	}
	return pos, nil
}

// eolAfter is the ending a new line written after line n takes: n's own, else the nearest earlier line's, else LF
// (S10, N10).
func (s *source) eolAfter(n int) string {
	for i := n - 1; i >= 0; i-- {
		if s.lines[i].eol != "" {
			return s.lines[i].eol
		}
	}
	return "\n"
}

// lineOf returns the 1-based line holding byte offset off.
func (s *source) lineOf(off int) int {
	return sort.Search(len(s.lines), func(i int) bool { return s.lines[i].next > off }) + 1
}

// textEdit replaces the original bytes [start, end) with text.
type textEdit struct {
	start, end int
	text       string
	seq        int
}

type splicer struct {
	src   *source
	step  int
	edits []textEdit
}

func (sp *splicer) add(start, end int, text string) {
	sp.edits = append(sp.edits, textEdit{start: start, end: end, text: text, seq: len(sp.edits)})
}

// spliceConfig writes plan's changes into data, whose parse is doc, and returns the new bytes.
func spliceConfig(data []byte, doc *yaml.Node, plan patchPlan) ([]byte, error) {
	if doc == nil || doc.Kind != yaml.DocumentNode || len(doc.Content) == 0 || doc.Content[0].Kind != yaml.MappingNode {
		return nil, fmt.Errorf("YAML root is not a mapping")
	}
	root := doc.Content[0]
	if root.Style&yaml.FlowStyle != 0 {
		return nil, shapeErr("the file's top level", shapeFlowMapping)
	}
	sp := &splicer{src: newSource(data), step: indentStep(root)}
	if err := sp.editConfiguration(root, plan); err != nil {
		return nil, err
	}
	if faultEdits != nil {
		faultEdits(sp.edits)
	}
	out, err := applyEdits(data, sp.edits)
	if err != nil {
		return nil, err
	}
	if faultOutput != nil {
		out = faultOutput(out)
	}
	if err := checkOutsideSpans(data, out, sp.edits); err != nil {
		return nil, err
	}
	return out, nil
}

// editConfiguration places the configuration section's operations, and intelligence's inside it.
func (sp *splicer) editConfiguration(root *yaml.Node, plan patchPlan) error {
	const path = "configuration"
	cfgOps, intelOps := plan.section(sectionConfiguration), plan.section(sectionIntelligence)
	needed := anySet(cfgOps) || anySet(intelOps)
	key, val, err := findEntry(root, "configuration", path)
	if err != nil {
		return err
	}
	switch {
	case val == nil:
		if !needed {
			return nil // S5: a mapping is created only when the patch sets a key in it
		}
		rootIndent, err := sp.mappingIndent("the file's top level", root)
		if err != nil {
			return err
		}
		lines, err := sp.mappingLines(rootIndent, "configuration", cfgOps, intelOps)
		if err != nil {
			return err
		}
		return sp.appendToMapping("", root, lines)
	case isNull(val):
		if !needed {
			return nil
		}
		indent, err := sp.keyIndent(path, key)
		if err != nil {
			return err
		}
		lines, err := sp.childLines(indent+sp.indent(1), cfgOps, intelOps)
		if err != nil {
			return err
		}
		return sp.fillNull(path, key, val, lines)
	}
	if err := sp.checkMapping(path, val); err != nil {
		return err
	}
	indent, err := sp.mappingIndent(path, val)
	if err != nil {
		return err
	}
	appended, err := sp.editEntries(path, val, cfgOps)
	if err != nil {
		return err
	}
	left := len(val.Content)/2 - countRemoved(val, cfgOps)
	if len(intelOps) > 0 {
		lines, removed, err := sp.editIntelligence(val, indent, intelOps)
		if err != nil {
			return err
		}
		appended = append(appended, lines...)
		left -= removed
	}
	left += countAppendedKeys(appended, indent)
	if err := sp.appendToMapping(path, val, appended); err != nil {
		return err
	}
	if left == 0 {
		// N6: an emptied configuration reads back as an empty mapping, not null.
		colon, err := sp.afterColon(path, key)
		if err != nil {
			return err
		}
		sp.add(colon, colon, " {}")
	}
	return nil
}

// editIntelligence places intelligence's operations. It returns lines to append to configuration (a new
// intelligence block), and 1 when the whole entry was removed (S7).
func (sp *splicer) editIntelligence(cfg *yaml.Node, cfgIndent string, ops []keyOp) ([]string, int, error) {
	const path = "configuration.intelligence"
	key, val, err := findEntry(cfg, "intelligence", path)
	if err != nil {
		return nil, 0, err
	}
	switch {
	case val == nil:
		if !anySet(ops) {
			return nil, 0, nil
		}
		lines, err := sp.mappingLines(cfgIndent, "intelligence", ops, nil)
		return lines, 0, err
	case isNull(val):
		if !anySet(ops) {
			return nil, 0, nil
		}
		lines, err := sp.childLines(cfgIndent+sp.indent(1), ops, nil)
		if err != nil {
			return nil, 0, err
		}
		return nil, 0, sp.fillNull(path, key, val, lines)
	}
	if err := sp.checkMapping(path, val); err != nil {
		return nil, 0, err
	}
	if emptiedBy(val, ops) {
		// S7 and N7: the whole entry goes, from its key line through its last value's last line.
		return nil, 1, sp.removeEntry(path, key, val, key.Line)
	}
	appended, err := sp.editEntries(path, val, ops)
	if err != nil {
		return nil, 0, err
	}
	return nil, 0, sp.appendToMapping(path, val, appended)
}

// editEntries replaces or removes each operation's key in mapping m, and returns the lines for absent keys to be
// appended, at m's key indentation (S1-S4, S6, N5).
func (sp *splicer) editEntries(path string, m *yaml.Node, ops []keyOp) ([]string, error) {
	indent, err := sp.mappingIndent(path, m)
	if err != nil {
		return nil, err
	}
	var appended []string
	for _, op := range ops {
		keyPath := path + "." + op.key
		key, val, err := findEntry(m, op.key, keyPath)
		if err != nil {
			return nil, err
		}
		switch {
		case val == nil && op.remove:
			// S3: an absent key stays absent.
		case val == nil:
			line, err := entryLine(keyPath, indent, op)
			if err != nil {
				return nil, err
			}
			appended = append(appended, line)
		case op.remove:
			if err := sp.removeEntry(keyPath, key, val, key.Line); err != nil {
				return nil, err
			}
		default:
			if err := sp.replaceValue(keyPath, key, val, op); err != nil {
				return nil, err
			}
		}
	}
	return appended, nil
}

// replaceValue writes op's value over val, the value of key. An equal typed value keeps the old bytes (N15).
func (sp *splicer) replaceValue(path string, key, val *yaml.Node, op keyOp) error {
	if sameAsOld(val, op.value) {
		return nil
	}
	if err := checkEditable(path, val); err != nil {
		return err
	}
	if items, isList := op.value.([]string); isList {
		return sp.replaceList(path, key, val, items)
	}
	switch val.Kind {
	case yaml.SequenceNode:
		return shapeErr(path, shapeListForScalar)
	case yaml.MappingNode:
		return shapeErr(path, shapeMappingForValue)
	}
	start, end, err := sp.scalarSpan(path, val)
	if err != nil {
		return err
	}
	style := yaml.Style(0)
	if val.Tag == tagStr {
		style = val.Style & (yaml.SingleQuotedStyle | yaml.DoubleQuotedStyle) // N9
	}
	token, err := renderValue(path, op.value, style)
	if err != nil {
		return err
	}
	if start == end {
		token = " " + token // an empty value: the token goes after the colon
	}
	sp.add(start, end, token)
	return nil
}

// replaceList writes items over val in val's form: flow stays flow, block stays block, null takes flow (S6, N5).
func (sp *splicer) replaceList(path string, key, val *yaml.Node, items []string) error {
	switch {
	case isNull(val):
		start, end, err := sp.scalarSpan(path, val)
		if err != nil {
			return err
		}
		text, err := renderFlowList(path, items)
		if err != nil {
			return err
		}
		if start == end {
			text = " " + text
		}
		sp.add(start, end, text)
		return nil
	case val.Kind == yaml.ScalarNode:
		return shapeErr(path, shapeScalarForList)
	case val.Kind == yaml.MappingNode:
		return shapeErr(path, shapeMappingForValue)
	case val.Style&yaml.FlowStyle != 0:
		start, end, err := sp.flowSpan(path, val)
		if err != nil {
			return err
		}
		text, err := renderFlowList(path, items)
		if err != nil {
			return err
		}
		sp.add(start, end, text)
		return nil
	}
	return sp.replaceBlockList(path, key, val, items)
}

// replaceBlockList rewrites a block sequence's item lines at the items' indentation; an empty list becomes [] after
// the key (S6).
func (sp *splicer) replaceBlockList(path string, key, val *yaml.Node, items []string) error {
	first, err := sp.src.line(val.Line)
	if err != nil {
		return err
	}
	dash, err := sp.src.offset(val.Line, val.Column)
	if err != nil {
		return err
	}
	prefix := string(sp.src.data[first.start:dash])
	if strings.Trim(prefix, " \t") != "" {
		return shapeErr(path, shapeKeyForm)
	}
	lastLine, err := sp.nodeEndLine(path, val)
	if err != nil {
		return err
	}
	last := sp.src.lines[lastLine-1]
	if len(items) == 0 {
		colon, err := sp.afterColon(path, key)
		if err != nil {
			return err
		}
		sp.add(colon, colon, " []")
		sp.removeLines(val.Line, lastLine)
		return nil
	}
	lines := make([]string, 0, len(items))
	for _, item := range items {
		token, err := renderValue(path, item, 0)
		if err != nil {
			return err
		}
		lines = append(lines, prefix+"- "+token)
	}
	eol := sp.src.eolAfter(lastLine)
	text := strings.Join(lines, eol)
	if last.eol != "" {
		text += last.eol
	}
	sp.add(first.start, last.next, text)
	return nil
}

// removeEntry removes key's entry: from the start of line firstLine through the last line of val (S3, S7).
func (sp *splicer) removeEntry(path string, key, val *yaml.Node, firstLine int) error {
	if _, err := sp.keyIndent(path, key); err != nil {
		return err
	}
	if err := checkEditable(path, val); err != nil {
		return err
	}
	lastLine, err := sp.nodeEndLine(path, val)
	if err != nil {
		return err
	}
	sp.removeLines(firstLine, lastLine)
	return nil
}

// removeLines removes lines first..last with their endings. When last has no ending (the end of a file without a
// final newline), the ending before first goes instead, so the file still ends without one (S10).
func (sp *splicer) removeLines(first, last int) {
	start, end := sp.src.lines[first-1].start, sp.src.lines[last-1].next
	if sp.src.lines[last-1].eol == "" && first > 1 {
		start = sp.src.lines[first-2].end
	}
	sp.add(start, end, "")
}

// fillNull begins a block mapping on the line after key, whose value val is null; a ~ or null token goes (N4).
func (sp *splicer) fillNull(path string, key, val *yaml.Node, lines []string) error {
	if err := checkEditable(path, val); err != nil {
		return err
	}
	if val.Value != "" {
		start, end, err := sp.scalarSpan(path, val)
		if err != nil {
			return err
		}
		if val.Line != key.Line {
			return shapeErr(path, shapeValueNextLine)
		}
		sp.add(start, end, "")
	}
	sp.insertAfterLine(key.Line, lines)
	return nil
}

// appendToMapping appends lines after m's last entry (S4, S5); m is the root when path is "".
func (sp *splicer) appendToMapping(path string, m *yaml.Node, lines []string) error {
	if len(lines) == 0 {
		return nil
	}
	lastLine, err := sp.mappingEndLine(path, m)
	if err != nil {
		return err
	}
	sp.insertAfterLine(lastLine, lines)
	return nil
}

// mappingEndLine is the last line of block mapping m's last entry, measured without the S8 checks: a sibling the
// patch does not change never blocks an append (S4, amended 2026-12-22).
func (sp *splicer) mappingEndLine(path string, m *yaml.Node) (int, error) {
	if len(m.Content) < 2 {
		return m.Line, nil
	}
	key := m.Content[len(m.Content)-2]
	return sp.extentEnd(joinPath(path, key.Value), m.Content[len(m.Content)-1], key.Column-1)
}

// extentEnd returns the last line of n's text. owner is the indentation, in characters, of the key or dash that owns
// n: a scalar's further lines are indented deeper than it. It measures shapes the edits refuse (S4).
func (sp *splicer) extentEnd(path string, n *yaml.Node, owner int) (int, error) {
	switch {
	case n.Kind == yaml.AliasNode:
		return n.Line, nil
	case n.Kind == yaml.ScalarNode:
		return sp.scalarExtentEnd(path, n, owner)
	case n.Style&yaml.FlowStyle != 0:
		start, err := sp.src.offset(n.Line, n.Column)
		if err != nil {
			return 0, err
		}
		end, _, ok := sp.flowEnd(start, n.Line)
		if !ok {
			return 0, fmt.Errorf("internal error: the end of %s's flow collection was not found", path)
		}
		return sp.src.lineOf(end - 1), nil
	case len(n.Content) == 0:
		return n.Line, nil
	case n.Kind == yaml.MappingNode:
		return sp.mappingEndLine(path, n)
	default: // a block sequence: its items are owned by its dashes, at its column
		return sp.extentEnd(path, n.Content[len(n.Content)-1], n.Column-1)
	}
}

// scalarExtentEnd returns the last line of scalar n's text: a quoted scalar's closing quote; a block scalar's last
// line indented deeper than owner (with keep chomping, its trailing blank lines too); a plain scalar's last
// continuation line (S4).
func (sp *splicer) scalarExtentEnd(path string, n *yaml.Node, owner int) (int, error) {
	start, err := sp.src.offset(n.Line, n.Column)
	if err != nil {
		return 0, err
	}
	data, ln := sp.src.data, sp.src.lines[n.Line-1]
	switch {
	case n.Style&(yaml.LiteralStyle|yaml.FoldedStyle) != 0:
		ind := bytes.IndexAny(data[start:ln.end], "|>")
		if ind < 0 {
			return 0, fmt.Errorf("internal error: the header of %s's block scalar was not found", path)
		}
		header := data[start+ind+1 : ln.end]
		keep := bytes.IndexByte(header[:len(header)-len(bytes.TrimLeft(header, "+-0123456789"))], '+') >= 0
		return sp.followingEnd(n.Line, owner, true, keep), nil
	case n.Style&(yaml.SingleQuotedStyle|yaml.DoubleQuotedStyle) != 0:
		q := bytes.IndexAny(data[start:ln.end], `"'`)
		if q < 0 {
			return 0, fmt.Errorf("internal error: the opening quote of %s was not found", path)
		}
		end, ok := scanQuoted(data, start+q, len(data))
		if !ok {
			return 0, fmt.Errorf("internal error: the closing quote of %s was not found", path)
		}
		return sp.src.lineOf(end - 1), nil
	}
	return sp.followingEnd(n.Line, owner, false, false), nil
}

// followingEnd returns the last line, from first on, of a scalar's text: the following lines indented deeper than
// owner, blank lines among them. A plain scalar ends at a comment line; a block scalar's lines may start with #, and
// with keep chomping its trailing blank lines are its own.
func (sp *splicer) followingEnd(first, owner int, block, keep bool) int {
	last := first
	for ln := first + 1; ln <= len(sp.src.lines); ln++ {
		line := sp.src.lines[ln-1]
		text := sp.src.data[line.start:line.end]
		body := bytes.TrimLeft(text, " ")
		if len(bytes.Trim(body, " \t")) == 0 {
			if keep {
				last = ln
			}
			continue
		}
		if len(text)-len(body) <= owner || (!block && body[0] == '#') {
			break
		}
		last = ln
	}
	return last
}

// insertAfterLine writes lines after line n, each with the ending of the line it follows (N10).
func (sp *splicer) insertAfterLine(n int, lines []string) {
	ln := sp.src.lines[n-1]
	eol := sp.src.eolAfter(n)
	text := strings.Join(lines, eol)
	if ln.eol == "" {
		text = eol + text // N10: the last line's ending first; the file still ends without one
	} else {
		text += eol
	}
	sp.add(ln.next, ln.next, text)
}

// afterColon returns the offset just after key's colon.
func (sp *splicer) afterColon(path string, key *yaml.Node) (int, error) {
	start, err := sp.src.offset(key.Line, key.Column)
	if err != nil {
		return 0, err
	}
	ln := sp.src.lines[key.Line-1]
	end := start + len(key.Value)
	if key.Style&(yaml.SingleQuotedStyle|yaml.DoubleQuotedStyle) != 0 {
		var ok bool
		if end, ok = scanQuoted(sp.src.data, start, ln.end); !ok {
			return 0, shapeErr(path, shapeKeyForm)
		}
	} else if end > ln.end || string(sp.src.data[start:end]) != key.Value {
		return 0, shapeErr(path, shapeKeyForm)
	}
	for end < ln.end && (sp.src.data[end] == ' ' || sp.src.data[end] == '\t') {
		end++
	}
	if end >= ln.end || sp.src.data[end] != ':' {
		return 0, shapeErr(path, shapeKeyForm)
	}
	return end + 1, nil
}

// keyIndent returns the blanks before key on its line; a key with anything else before it is refused.
func (sp *splicer) keyIndent(path string, key *yaml.Node) (string, error) {
	start, err := sp.src.offset(key.Line, key.Column)
	if err != nil {
		return "", err
	}
	prefix := string(sp.src.data[sp.src.lines[key.Line-1].start:start])
	if strings.Trim(prefix, " \t") != "" {
		return "", shapeErr(path, shapeKeyForm)
	}
	return prefix, nil
}

// mappingIndent is the indentation of m's keys, read from its first key.
func (sp *splicer) mappingIndent(path string, m *yaml.Node) (string, error) {
	if len(m.Content) == 0 {
		return "", shapeErr(path, shapeFlowMapping)
	}
	return sp.keyIndent(path, m.Content[0])
}

func (sp *splicer) indent(levels int) string { return strings.Repeat(" ", levels*sp.step) }

// mappingLines is a new mapping entry: "key:" at indent, then its keys one step in (S5).
func (sp *splicer) mappingLines(indent, key string, ops, intelOps []keyOp) ([]string, error) {
	children, err := sp.childLines(indent+sp.indent(1), ops, intelOps)
	if err != nil {
		return nil, err
	}
	return append([]string{indent + key + ":"}, children...), nil
}

// childLines are the set operations' entries at indent, then a nested intelligence block for intelOps' sets.
func (sp *splicer) childLines(indent string, ops, intelOps []keyOp) ([]string, error) {
	var lines []string
	for _, op := range ops {
		if op.remove {
			continue
		}
		line, err := entryLine(sectionPath(op), indent, op)
		if err != nil {
			return nil, err
		}
		lines = append(lines, line)
	}
	if anySet(intelOps) {
		nested, err := sp.mappingLines(indent, "intelligence", intelOps, nil)
		if err != nil {
			return nil, err
		}
		lines = append(lines, nested...)
	}
	return lines, nil
}

func sectionPath(op keyOp) string {
	if op.section == sectionIntelligence {
		return "configuration.intelligence." + op.key
	}
	return "configuration." + op.key
}

// entryLine is one new "key: value" line; a list takes the flow form (N5).
func entryLine(path, indent string, op keyOp) (string, error) {
	var token string
	var err error
	if items, isList := op.value.([]string); isList {
		token, err = renderFlowList(path, items)
	} else {
		token, err = renderValue(path, op.value, 0)
	}
	if err != nil {
		return "", err
	}
	return indent + op.key + ": " + token, nil
}

// countAppendedKeys counts the appended lines that are keys of the mapping at indent (not a new block's children).
func countAppendedKeys(lines []string, indent string) int {
	n := 0
	for _, line := range lines {
		if strings.HasPrefix(line, indent) && !strings.HasPrefix(line[len(indent):], " ") {
			n++
		}
	}
	return n
}

// countRemoved counts ops that remove a key present in m.
func countRemoved(m *yaml.Node, ops []keyOp) int {
	n := 0
	for _, op := range ops {
		if op.remove && hasKey(m, op.key) {
			n++
		}
	}
	return n
}

// emptiedBy reports whether ops leave mapping m with no entry (S7).
func emptiedBy(m *yaml.Node, ops []keyOp) bool {
	if anySet(ops) {
		return false
	}
	for i := 0; i+1 < len(m.Content); i += 2 {
		k := m.Content[i].Value
		if !slices.ContainsFunc(ops, func(op keyOp) bool { return op.key == k }) {
			return false
		}
	}
	return true
}

func hasKey(m *yaml.Node, key string) bool {
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			return true
		}
	}
	return false
}

// findEntry returns key's key and value nodes in m, or nils when absent; a duplicated key is refused (S8).
func findEntry(m *yaml.Node, key, path string) (*yaml.Node, *yaml.Node, error) {
	var k, v *yaml.Node
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value != key {
			continue
		}
		if k != nil {
			return nil, nil, shapeErr(path, shapeDuplicate)
		}
		k, v = m.Content[i], m.Content[i+1]
	}
	return k, v, nil
}

func isNull(n *yaml.Node) bool {
	return n.Kind == yaml.ScalarNode && n.Tag == tagNull && n.Style&yaml.TaggedStyle == 0 && n.Anchor == ""
}

// checkEditable refuses an anchor, an alias or an explicit tag on a node the patch changes (S8).
func checkEditable(path string, n *yaml.Node) error {
	switch {
	case n.Kind == yaml.AliasNode:
		return shapeErr(path, shapeAlias)
	case n.Anchor != "":
		return shapeErr(path, shapeAnchor)
	case n.Style&yaml.TaggedStyle != 0:
		return shapeErr(path, shapeTag)
	}
	return nil
}

// checkMapping refuses a configuration or intelligence value that is not a plain block mapping (S8, N4).
func (sp *splicer) checkMapping(path string, n *yaml.Node) error {
	if err := checkEditable(path, n); err != nil {
		return err
	}
	switch {
	case n.Kind == yaml.ScalarNode:
		return shapeErr(path, shapeScalarForMapping)
	case n.Kind == yaml.SequenceNode:
		return shapeErr(path, shapeListForMapping)
	case n.Style&yaml.FlowStyle != 0:
		return shapeErr(path, shapeFlowMapping)
	}
	return nil
}

// scalarSpan returns the byte span of a one-line scalar's token; an empty null value's span is empty (N2).
func (sp *splicer) scalarSpan(path string, n *yaml.Node) (int, int, error) {
	if n.Style&(yaml.LiteralStyle|yaml.FoldedStyle) != 0 {
		return 0, 0, shapeErr(path, shapeBlockScalar)
	}
	start, err := sp.src.offset(n.Line, n.Column)
	if err != nil {
		return 0, 0, err
	}
	ln := sp.src.lines[n.Line-1]
	data := sp.src.data
	if start < ln.end && data[start] == '!' {
		return 0, 0, shapeErr(path, shapeTag) // a non-specific tag, which yaml.v3 does not mark as tagged (S8)
	}
	if n.Style&(yaml.SingleQuotedStyle|yaml.DoubleQuotedStyle) != 0 {
		end, ok := scanQuoted(data, start, ln.end)
		if !ok {
			return 0, 0, shapeErr(path, shapeMultiline)
		}
		return start, end, nil
	}
	if n.Tag == tagNull && n.Value == "" {
		return start, start, nil
	}
	end := scanPlain(data, start, ln.end)
	if string(data[start:end]) != n.Value {
		return 0, 0, shapeErr(path, shapeMultiline)
	}
	return start, end, nil
}

// scanPlain returns the end of a plain token starting at start: a # after a blank, or the line's end, with trailing
// blanks trimmed (N2).
func scanPlain(data []byte, start, lineEnd int) int {
	end := start
	for end < lineEnd && (data[end] != '#' || end == start || (data[end-1] != ' ' && data[end-1] != '\t')) {
		end++
	}
	for end > start && (data[end-1] == ' ' || data[end-1] == '\t') {
		end--
	}
	return end
}

// scanQuoted returns the offset after the closing quote of the quoted token at start, honouring a backslash escape
// in double quotes and a doubled quote in single quotes; ok is false when the token does not close on its line (N2).
func scanQuoted(data []byte, start, lineEnd int) (int, bool) {
	if start >= lineEnd {
		return 0, false
	}
	quote := data[start]
	for i := start + 1; i < lineEnd; i++ {
		switch {
		case quote == '"' && data[i] == '\\':
			i++
		case data[i] == quote && quote == '\'' && i+1 < lineEnd && data[i+1] == '\'':
			i++
		case data[i] == quote:
			return i + 1, true
		}
	}
	return 0, false
}

// flowSpan returns the byte span of a changed flow collection, from its opening bracket to its matching close; a tag
// on it, or a quoted item over more than one line, is refused (S8, N2).
func (sp *splicer) flowSpan(path string, n *yaml.Node) (int, int, error) {
	start, err := sp.src.offset(n.Line, n.Column)
	if err != nil {
		return 0, 0, err
	}
	if start < len(sp.src.data) && sp.src.data[start] == '!' {
		return 0, 0, shapeErr(path, shapeTag)
	}
	end, multiline, ok := sp.flowEnd(start, n.Line)
	switch {
	case !ok:
		return 0, 0, fmt.Errorf("internal error: the end of %s's flow collection was not found", path)
	case multiline:
		return 0, 0, shapeErr(path, shapeMultiline)
	}
	return start, end, nil
}

// flowEnd scans the flow collection whose text starts at byte start, on line ln, and returns the offset after its
// matching close. A quote opens a quoted scalar only at a token start: after [, { or ",", after a ":" or "?"
// indicator, or after an anchor or tag, with blanks, line ends and comments between. A quote inside a plain item is
// plain text (N2, amended 2026-12-22). multiline reports a quoted scalar that runs over a line end.
func (sp *splicer) flowEnd(start, ln int) (end int, multiline, ok bool) {
	data, lines := sp.src.data, sp.src.lines
	depth, tokenStart, afterQuoted := 0, false, false
	li, i := ln-1, start
	for li < len(lines) {
		line := lines[li]
		if i >= line.end {
			li++
			if li < len(lines) {
				i = lines[li].start
			}
			continue
		}
		c := data[i]
		blankAfter := i+1 >= line.end || data[i+1] == ' ' || data[i+1] == '\t'
		switch {
		case c == ' ' || c == '\t':
			i++
			continue // a blank keeps the token state
		case c == '#' && (i == line.start || data[i-1] == ' ' || data[i-1] == '\t'):
			i = line.end // a comment runs to the line's end
			continue
		case (c == '"' || c == '\'') && tokenStart:
			closeAt, closed := scanQuoted(data, i, len(data))
			if !closed {
				return 0, false, false
			}
			if closeAt > line.end {
				multiline = true
				li = sp.src.lineOf(closeAt-1) - 1
			}
			i, tokenStart, afterQuoted = closeAt, false, true
			continue
		case (c == '!' || c == '&') && tokenStart:
			for i < line.end && !strings.ContainsRune(" \t,[]{}", rune(data[i])) {
				i++
			}
			continue // the node's content follows its properties: still a token start
		case c == '[' || c == '{':
			depth++
			tokenStart = true
		case c == ']' || c == '}':
			depth--
			if depth == 0 {
				return i + 1, multiline, true
			}
			tokenStart = false
		case c == ',':
			tokenStart = true
		case c == ':' && (afterQuoted || blankAfter), c == '?' && tokenStart && blankAfter:
			tokenStart = true
		default:
			tokenStart = false
		}
		afterQuoted = false
		i++
	}
	return 0, false, false
}

// nodeEndLine returns the last line n's text occupies; a shape it cannot measure is refused.
func (sp *splicer) nodeEndLine(path string, n *yaml.Node) (int, error) {
	if n.Kind != yaml.MappingNode || path != "" {
		if err := checkEditable(path, n); err != nil {
			return 0, err
		}
	}
	switch {
	case n.Kind == yaml.ScalarNode:
		if _, _, err := sp.scalarSpan(path, n); err != nil {
			return 0, err
		}
		return n.Line, nil
	case n.Style&yaml.FlowStyle != 0:
		_, end, err := sp.flowSpan(path, n)
		if err != nil {
			return 0, err
		}
		return sp.src.lineOf(end - 1), nil
	case len(n.Content) == 0:
		return n.Line, nil
	case n.Kind == yaml.MappingNode:
		last := len(n.Content) - 1
		return sp.nodeEndLine(joinPath(path, n.Content[last-1].Value), n.Content[last])
	default:
		return sp.nodeEndLine(path, n.Content[len(n.Content)-1])
	}
}

func joinPath(path, key string) string {
	if path == "" {
		return key
	}
	return path + "." + key
}

// indentStep is the file's indentation step: the first nested block mapping's key column less its parent key's
// column, else two spaces (S5).
func indentStep(m *yaml.Node) int {
	if step, found := findStep(m); found {
		return step
	}
	return 2
}

func findStep(m *yaml.Node) (int, bool) {
	for i := 0; i+1 < len(m.Content); i += 2 {
		k, v := m.Content[i], m.Content[i+1]
		if v.Kind != yaml.MappingNode || v.Style&yaml.FlowStyle != 0 || len(v.Content) == 0 {
			continue
		}
		if step := v.Content[0].Column - k.Column; step > 0 {
			return step, true
		}
		if step, found := findStep(v); found {
			return step, true
		}
	}
	return 0, false
}

// renderValue is one scalar token: a string as a !!str node in style (quoted when its plain form would resolve to
// another type, N1; double-quoted when it would span lines, N8); numbers and bools as yaml.v3 renders them (N11).
func renderValue(path string, value any, style yaml.Style) (string, error) {
	s, isString := value.(string)
	if !isString {
		out, err := yaml.Marshal(value)
		if err != nil {
			return "", fmt.Errorf("render %s: %w", path, err)
		}
		return strings.TrimSuffix(string(out), "\n"), nil
	}
	if !utf8.ValidString(s) {
		return "", fmt.Errorf("cannot save %s: the value is not valid UTF-8", path)
	}
	if strings.ContainsAny(s, lineBreaks) {
		style = yaml.DoubleQuotedStyle // N8: yaml.v3 escapes every break in double quotes
	}
	token, err := renderNode(&yaml.Node{Kind: yaml.ScalarNode, Tag: tagStr, Value: s, Style: style})
	if err == nil && strings.ContainsAny(token, lineBreaks) {
		token, err = renderNode(&yaml.Node{Kind: yaml.ScalarNode, Tag: tagStr, Value: s, Style: yaml.DoubleQuotedStyle})
	}
	if err != nil {
		return "", fmt.Errorf("render %s: %w", path, err)
	}
	if strings.ContainsAny(token, lineBreaks) {
		return "", fmt.Errorf("cannot save %s: the value does not fit on one line", path)
	}
	return token, nil
}

// renderFlowList is a list in the flow form, [a, b], or [] (S6, N5).
func renderFlowList(path string, items []string) (string, error) {
	seq := &yaml.Node{Kind: yaml.SequenceNode, Tag: tagSeq, Style: yaml.FlowStyle}
	for _, item := range items {
		if !utf8.ValidString(item) {
			return "", fmt.Errorf("cannot save %s: an item is not valid UTF-8", path)
		}
		node := &yaml.Node{Kind: yaml.ScalarNode, Tag: tagStr, Value: item}
		if strings.ContainsAny(item, lineBreaks) {
			node.Style = yaml.DoubleQuotedStyle // N8
		}
		seq.Content = append(seq.Content, node)
	}
	token, err := renderNode(seq)
	if err != nil {
		return "", fmt.Errorf("render %s: %w", path, err)
	}
	if strings.ContainsAny(token, lineBreaks) {
		return "", fmt.Errorf("cannot save %s: the list does not fit on one line", path)
	}
	return token, nil
}

func renderNode(n *yaml.Node) (string, error) {
	out, err := yaml.Marshal(n)
	if err != nil {
		return "", err
	}
	return strings.TrimSuffix(string(out), "\n"), nil
}

// applyEdits sorts the edits and applies them from the end of the file backwards. At one offset an insertion goes
// before a replacement, and insertions keep the order they were made in.
func applyEdits(data []byte, edits []textEdit) ([]byte, error) {
	sortEdits(edits)
	for i := 1; i < len(edits); i++ {
		if edits[i].start < edits[i-1].end {
			return nil, fmt.Errorf("internal error: overlapping edits at byte %d", edits[i].start)
		}
	}
	out := slices.Clone(data)
	for i := len(edits) - 1; i >= 0; i-- {
		e := edits[i]
		out = slices.Concat(out[:e.start], []byte(e.text), out[e.end:])
	}
	return out, nil
}

func sortEdits(edits []textEdit) {
	sort.SliceStable(edits, func(i, j int) bool {
		a, b := edits[i], edits[j]
		if a.start != b.start {
			return a.start < b.start
		}
		if ai, bi := a.start == a.end, b.start == b.end; ai != bi {
			return ai
		}
		return a.seq < b.seq
	})
}

// checkOutsideSpans refuses the splice when any byte outside the edit spans differs from the original (N3).
func checkOutsideSpans(orig, out []byte, edits []textEdit) error {
	pos, prev := 0, 0
	for _, e := range edits {
		keep := orig[prev:e.start]
		if !bytes.HasPrefix(out[pos:], keep) {
			return fmt.Errorf("the spliced config changed bytes outside the changed keys near byte %d", prev)
		}
		pos += len(keep)
		if !bytes.HasPrefix(out[pos:], []byte(e.text)) {
			return fmt.Errorf("the spliced config changed bytes outside the changed keys near byte %d", e.start)
		}
		pos += len(e.text)
		prev = e.end
	}
	if !bytes.Equal(out[pos:], orig[prev:]) {
		return fmt.Errorf("the spliced config changed bytes outside the changed keys near byte %d", prev)
	}
	return nil
}

// checkSplicedValues decodes the original and the spliced bytes and refuses the splice unless the spliced values are
// the original's with plan applied, types included; the error names the first differing path (S9).
func checkSplicedValues(orig, spliced []byte, plan patchPlan) error {
	var before, after any
	if err := yaml.Unmarshal(orig, &before); err != nil {
		return fmt.Errorf("decode the existing config: %w", err)
	}
	if err := yaml.Unmarshal(spliced, &after); err != nil {
		return fmt.Errorf("decode the spliced config: %w", err)
	}
	want := applyPlanToValue(normalize(before), plan)
	if path, same := sameValue("", want, normalize(after)); !same {
		if underMerge(orig, path) {
			return shapeErr(path, shapeMerge) // N17
		}
		return fmt.Errorf("the spliced config does not match the patch at %s", path)
	}
	return nil
}

// underMerge reports whether a mapping on the way to path, in the original, holds a merge key (<<), so the differing
// value is one the merge supplies (N17).
func underMerge(orig []byte, path string) bool {
	var doc yaml.Node
	if err := yaml.Unmarshal(orig, &doc); err != nil || len(doc.Content) == 0 {
		return false
	}
	m := doc.Content[0]
	parts := strings.Split(path, ".")
	for i, part := range parts {
		if m.Kind != yaml.MappingNode {
			return false
		}
		if _, merge, err := findEntry(m, "<<", path); err != nil || merge != nil {
			return true // a merge key, or several of them
		}
		if i == len(parts)-1 {
			return false
		}
		_, next, err := findEntry(m, part, path)
		if err != nil || next == nil {
			return false
		}
		m = next
	}
	return false
}

// sameAsOld reports whether node n decodes to value, types compared as S9 compares them (N15, amended 2026-12-22).
func sameAsOld(n *yaml.Node, value any) bool {
	var old any
	if err := n.Decode(&old); err != nil {
		return false
	}
	want := value
	if items, isList := value.([]string); isList {
		list := make([]any, len(items))
		for i, item := range items {
			list[i] = item
		}
		want = list
	}
	_, same := sameValue("", want, normalize(old))
	return same
}

// applyPlanToValue applies plan to a decoded document as the splice does: a mapping is created only for a set, an
// emptied intelligence is deleted (S5, S7, N4, N6).
func applyPlanToValue(doc any, plan patchPlan) any {
	root, ok := doc.(map[string]any)
	if !ok {
		return doc
	}
	cfgOps, intelOps := plan.section(sectionConfiguration), plan.section(sectionIntelligence)
	cfg, ok := root["configuration"].(map[string]any)
	if !ok {
		if root["configuration"] != nil || (!anySet(cfgOps) && !anySet(intelOps)) {
			return root
		}
		cfg = map[string]any{}
		root["configuration"] = cfg
	}
	applyOps(cfg, cfgOps)
	if len(intelOps) == 0 {
		return root
	}
	intel, ok := cfg["intelligence"].(map[string]any)
	if !ok {
		if cfg["intelligence"] != nil || !anySet(intelOps) {
			return root
		}
		intel = map[string]any{}
	}
	applyOps(intel, intelOps)
	if len(intel) == 0 {
		delete(cfg, "intelligence")
	} else {
		cfg["intelligence"] = intel
	}
	return root
}

func applyOps(m map[string]any, ops []keyOp) {
	for _, op := range ops {
		if op.remove {
			delete(m, op.key)
			continue
		}
		if items, isList := op.value.([]string); isList {
			list := make([]any, len(items))
			for i, item := range items {
				list[i] = item
			}
			m[op.key] = list
			continue
		}
		m[op.key] = op.value
	}
}

// normalize turns yaml.v3's map[any]any into map[string]any, recursively.
func normalize(v any) any {
	switch t := v.(type) {
	case map[string]any:
		for k, item := range t {
			t[k] = normalize(item)
		}
		return t
	case map[any]any:
		m := make(map[string]any, len(t))
		for k, item := range t {
			m[fmt.Sprint(k)] = normalize(item)
		}
		return m
	case []any:
		for i, item := range t {
			t[i] = normalize(item)
		}
		return t
	}
	return v
}

// sameValue compares decoded values with their types; an int and a float are equal when numerically equal (N11).
func sameValue(path string, want, got any) (string, bool) {
	switch w := want.(type) {
	case map[string]any:
		g, ok := got.(map[string]any)
		if !ok {
			return displayPath(path), false
		}
		keys := make([]string, 0, len(w)+len(g))
		for k := range w {
			keys = append(keys, k)
		}
		for k := range g {
			if _, dup := w[k]; !dup {
				keys = append(keys, k)
			}
		}
		sort.Strings(keys)
		for _, k := range keys {
			child := joinPath(path, k)
			wv, wok := w[k]
			gv, gok := g[k]
			if wok != gok {
				return child, false
			}
			if p, same := sameValue(child, wv, gv); !same {
				return p, false
			}
		}
		return "", true
	case []any:
		g, ok := got.([]any)
		if !ok || len(g) != len(w) {
			return displayPath(path), false
		}
		for i := range w {
			if p, same := sameValue(fmt.Sprintf("%s[%d]", path, i), w[i], g[i]); !same {
				return p, false
			}
		}
		return "", true
	}
	if wf, wok := number(want); wok {
		gf, gok := number(got)
		if gok && (wf == gf || (math.IsNaN(wf) && math.IsNaN(gf))) {
			return "", true
		}
		return displayPath(path), false
	}
	if reflect.TypeOf(want) != reflect.TypeOf(got) || !reflect.DeepEqual(want, got) {
		return displayPath(path), false
	}
	return "", true
}

func displayPath(path string) string {
	if path == "" {
		return "the file's top level"
	}
	return path
}

func number(v any) (float64, bool) {
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return float64(rv.Int()), true
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return float64(rv.Uint()), true
	case reflect.Float32, reflect.Float64:
		return rv.Float(), true
	}
	return 0, false
}
