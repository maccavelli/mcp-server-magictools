package logging

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	"errors"
	"io"
	"log/slog"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/maccavelli/mcp-server-magictools/internal/util"
)

// The stdin wire tap (0057 D7, OPEN-3). MCP stdio is one message per line, so the tap collects each line and logs it
// with the user prompt's value redacted. The bytes handed to the server are never changed.

// wireTapLineMax bounds what the tap holds of one line. A longer line is logged as its size only.
const wireTapLineMax = 1 << 20

const (
	wireInMessage  = "[WIRE-IN]"
	wireRedacted   = `"[REDACTED]"`
	wirePromptName = "user_prompt"
	wireMetaName   = "magictools/user_prompt"
)

// WireTapReader logs what it reads, line by line, at TRACE. One goroutine reads it at a time; Close touches none of
// the tap's state, so it may run beside a Read.
type WireTapReader struct {
	Rc  io.ReadCloser
	Ctx context.Context

	line []byte // the line so far
	over int    // the size of a line past wireTapLineMax, which is no longer held
}

func (w *WireTapReader) Read(p []byte) (n int, err error) {
	n, err = w.Rc.Read(p)
	w.collect(p[:n])
	if err != nil {
		w.endLine()
	}
	return
}

func (w *WireTapReader) Close() error {
	return w.Rc.Close()
}

func (w *WireTapReader) collect(b []byte) {
	for len(b) > 0 {
		chunk, rest, ended := bytes.Cut(b, []byte{'\n'})
		switch {
		case w.over > 0:
			w.over += len(chunk)
		case len(w.line)+len(chunk) > wireTapLineMax:
			w.over, w.line = len(w.line)+len(chunk), nil
		default:
			w.line = append(w.line, chunk...)
		}
		if ended {
			w.endLine()
		}
		b = rest
	}
}

// endLine logs the collected line and starts the next. The level is asked here, not while collecting: a line that
// began while TRACE was off must not be logged from its middle.
func (w *WireTapReader) endLine() {
	line, over := bytes.TrimSuffix(w.line, []byte{'\r'}), w.over
	w.line, w.over = w.line[:0], 0
	if (len(line) == 0 && over == 0) || !slog.Default().Enabled(w.Ctx, util.LevelTrace) {
		return
	}
	if over > 0 {
		slog.Log(w.Ctx, util.LevelTrace, wireInMessage, "bytes", over, "withheld", "line over "+strconv.Itoa(wireTapLineMax))
		return
	}
	shown, ok := redactWireLine(line)
	if !ok {
		slog.Log(w.Ctx, util.LevelTrace, wireInMessage, "bytes", len(line), "withheld", "unparsed line names the user prompt")
		return
	}
	slog.Log(w.Ctx, util.LevelTrace, wireInMessage, "raw", string(shown))
}

// RedactUserPrompt returns a payload as a log record may hold it, under the tap's rules (0057 D7, OPEN-4): the
// prompt's value replaced or, for a payload that names the prompt and is not one JSON value, its size only.
func RedactUserPrompt(payload []byte) string {
	shown, ok := redactWireLine(payload)
	if !ok {
		return "[WITHHELD: " + strconv.Itoa(len(payload)) + " bytes name the user prompt]"
	}
	return string(shown)
}

// wireSpan is the bytes [from, to) of a line that the log shows as with.
type wireSpan struct {
	from, to int
	with     []byte
}

// redactWireLine returns line as it may be logged: the value of every user_prompt member replaced, at any depth and
// inside strings that hold JSON, and every other byte as received. It reports false for a line that is not one JSON
// value and names the prompt, which must not be logged at all.
func redactWireLine(line []byte) ([]byte, bool) {
	dec := jsontext.NewDecoder(bytes.NewReader(line), jsontext.AllowDuplicateNames(true))
	var spans []wireSpan
	err := wireWalk(dec, &spans)
	if err == nil {
		if _, next := dec.ReadToken(); !errors.Is(next, io.EOF) {
			err = errors.New("more than one value")
		}
	}
	if err != nil {
		return line, !namesUserPrompt(line)
	}
	if len(spans) == 0 {
		return line, true
	}
	var out []byte
	last := 0
	for _, s := range spans {
		out = append(append(out, line[last:s.from]...), s.with...)
		last = s.to
	}
	return append(out, line[last:]...), true
}

// wireWalk reads one value from dec, adding the spans to replace.
func wireWalk(dec *jsontext.Decoder, spans *[]wireSpan) error {
	switch dec.PeekKind() {
	case '{', '[':
		return wireWalkContainer(dec, spans)
	case '"':
		return wireWalkString(dec, spans)
	default:
		_, err := dec.ReadValue()
		return err
	}
}

func wireWalkContainer(dec *jsontext.Decoder, spans *[]wireSpan) error {
	open, err := dec.ReadToken()
	if err != nil {
		return err
	}
	object := open.Kind() == '{'
	for k := dec.PeekKind(); k != '}' && k != ']'; k = dec.PeekKind() {
		if !object {
			if err := wireWalk(dec, spans); err != nil {
				return err
			}
			continue
		}
		name, err := dec.ReadToken()
		if err != nil {
			return err
		}
		// Letter case is folded as the argument decoder folds it.
		if n := name.String(); !strings.EqualFold(n, wirePromptName) && !strings.EqualFold(n, wireMetaName) {
			if err := wireWalk(dec, spans); err != nil {
				return err
			}
			continue
		}
		value, err := dec.ReadValue()
		if err != nil {
			return err
		}
		end := int(dec.InputOffset())
		*spans = append(*spans, wireSpan{end - len(value), end, []byte(wireRedacted)})
	}
	_, err = dec.ReadToken()
	return err
}

// wireWalkString redacts inside a string that holds JSON, such as stringified arguments. A string that names the
// prompt and is not JSON is replaced whole.
func wireWalkString(dec *jsontext.Decoder, spans *[]wireSpan) error {
	value, err := dec.ReadValue()
	if err != nil {
		return err
	}
	end := int(dec.InputOffset())
	start := end - len(value)
	text, err := jsontext.AppendUnquote(nil, value)
	if err != nil {
		return err
	}
	if !namesUserPrompt(text) {
		return nil
	}
	shown, ok := redactWireLine(text)
	switch {
	case !ok:
		*spans = append(*spans, wireSpan{start, end, []byte(wireRedacted)})
	case !bytes.Equal(shown, text):
		quoted, err := jsontext.AppendQuote(nil, shown)
		if err != nil {
			return err
		}
		*spans = append(*spans, wireSpan{start, end, quoted})
	}
	return nil
}

var wireEscape = regexp.MustCompile(`\\+u[0-9a-fA-F]{4}`)

// namesUserPrompt reports whether text, with its \u escapes decoded, contains the prompt's name in any letter case.
func namesUserPrompt(text []byte) bool {
	decoded := wireEscape.ReplaceAllFunc(text, func(esc []byte) []byte {
		r, err := strconv.ParseUint(string(esc[len(esc)-4:]), 16, 16)
		if err != nil {
			return esc
		}
		return utf8.AppendRune(nil, rune(r))
	})
	// The long s is the one other letter that folds to a letter of the name.
	lower := strings.ReplaceAll(strings.ToLower(string(decoded)), "\u017f", "s")
	return strings.Contains(lower, wirePromptName)
}
