package logging

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"strconv"
	"strings"
	"sync"
	"testing"
	"testing/iotest"

	"github.com/maccavelli/mcp-server-magictools/internal/util"
)

// wireLog collects the tap's records: the raw text of each, or "size=N" for a line logged by size only.
type wireLog struct {
	mu    sync.Mutex
	level slog.LevelVar
	lines []string
}

func (w *wireLog) Enabled(_ context.Context, l slog.Level) bool { return l >= w.level.Level() }
func (w *wireLog) WithAttrs([]slog.Attr) slog.Handler           { return w }
func (w *wireLog) WithGroup(string) slog.Handler                { return w }

func (w *wireLog) Handle(_ context.Context, r slog.Record) error {
	if r.Message != "[WIRE-IN]" && r.Message != "[WIRE-OUT]" {
		return nil
	}
	line := ""
	r.Attrs(func(a slog.Attr) bool {
		switch a.Key {
		case "raw":
			line = a.Value.String()
		case "bytes":
			line = "size=" + a.Value.String()
		}
		return true
	})
	w.mu.Lock()
	defer w.mu.Unlock()
	w.lines = append(w.lines, line)
	return nil
}

func (w *wireLog) got() []string {
	w.mu.Lock()
	defer w.mu.Unlock()
	return append([]string(nil), w.lines...)
}

func captureWire(t *testing.T) *wireLog {
	t.Helper()
	w := &wireLog{}
	w.level.Set(util.LevelTrace)
	prev := slog.Default()
	slog.SetDefault(slog.New(w))
	t.Cleanup(func() { slog.SetDefault(prev) })
	return w
}

func tapOf(r io.Reader) *WireTapReader {
	return &WireTapReader{Rc: io.NopCloser(r), Ctx: context.Background()}
}

// tapped reads input through a tap to its end and returns what the tap logged.
func tapped(t *testing.T, input string) []string {
	t.Helper()
	w := captureWire(t)
	out, err := io.ReadAll(tapOf(strings.NewReader(input)))
	if err != nil || string(out) != input {
		t.Fatalf("FAIL [W13] the tap changed the stream (err %v)", err)
	}
	return w.got()
}

func wantLines(t *testing.T, name string, got []string, want ...string) {
	t.Helper()
	if strings.Join(got, "\x00") != strings.Join(want, "\x00") || len(got) != len(want) {
		t.Errorf("FAIL %s: logged %.300q, want %.300q", name, got, want)
	}
}

func TestWireTapRedactsUserPrompt(t *testing.T) {
	const r = `"[REDACTED]"`
	cases := []struct{ name, in, want string }{
		{"[W1] argument", `{"id":1,"params":{"arguments":{"query":"q","user_prompt":"zzsecret"},"name":"align_tools"}}`,
			`{"id":1,"params":{"arguments":{"query":"q","user_prompt":` + r + `},"name":"align_tools"}}`},
		{"[W1] meta", `{"params":{"_meta":{"magictools/user_prompt" : "zzsecret", "k":1}}}`,
			`{"params":{"_meta":{"magictools/user_prompt" : ` + r + `, "k":1}}}`},
		{"[W1] deep", `{"a":[{"b":{"c":[{"user_prompt":"zzsecret"}]}}],"user_prompt":"zzsecret2"}`,
			`{"a":[{"b":{"c":[{"user_prompt":` + r + `}]}}],"user_prompt":` + r + `}`},
		{"[W1] batch", `[{"params":{"arguments":{"user_prompt":"zzsecret"}}},{"params":{"_meta":{"magictools/user_prompt":"zzsecret2"}}}]`,
			`[{"params":{"arguments":{"user_prompt":` + r + `}}},{"params":{"_meta":{"magictools/user_prompt":` + r + `}}}]`},
		{"[W2] escaped name", `{"user\u005fprompt":"zzsecret"}`, `{"user\u005fprompt":` + r + `}`},
		{"[W3] upper case", `{"User_Prompt":"zzsecret","USER_PROMPT":"zzsecret2"}`,
			`{"User_Prompt":` + r + `,"USER_PROMPT":` + r + `}`},
		{"[W3] long s", "{\"u\u017fer_prompt\":\"zzsecret\"}", "{\"u\u017fer_prompt\":" + r + "}"},
		{"[W4] number", `{"user_prompt":12345,"n":1}`, `{"user_prompt":` + r + `,"n":1}`},
		{"[W4] object", `{"user_prompt":{"text":"zzsecret"}}`, `{"user_prompt":` + r + `}`},
		{"[W4] array", `{"user_prompt":["zzsecret"]}`, `{"user_prompt":` + r + `}`},
		{"[W4] null", `{"user_prompt":null}`, `{"user_prompt":` + r + `}`},
		{"[W5] repeated", `{"user_prompt":"zzsecret","user_prompt":"zzsecret2"}`,
			`{"user_prompt":` + r + `,"user_prompt":` + r + `}`},
		{"[W5] shadowed", `{"a":{"user_prompt":"zzsecret"},"a":1}`, `{"a":{"user_prompt":` + r + `},"a":1}`},
		{"[W6] stringified", `{"arguments":"{\"user_prompt\":\"zzsecret\",\"q\":\"<a>\"}"}`,
			`{"arguments":"{\"user_prompt\":\"[REDACTED]\",\"q\":\"<a>\"}"}`},
		{"[W6] stringified twice", `{"a":"{\"b\":\"{\\\"user_prompt\\\":\\\"zzsecret\\\"}\"}"}`,
			`{"a":"{\"b\":\"{\\\"user_prompt\\\":\\\"[REDACTED]\\\"}\"}"}`},
		{"[W6] broken string", `{"arguments":"{\"user_prompt\":\"zzsecret\",}"}`, `{"arguments":` + r + `}`},
		{"[W6] fenced string", "{\"arguments\":\"```json {\\\"user_prompt\\\":\\\"zzsecret\\\"}```\"}",
			`{"arguments":` + r + `}`},
		{"[W8] other keys kept", `{"query":"prompt for user","user_prompts":"kept","x":[1,2.50,true,null,""]}`,
			`{"query":"prompt for user","user_prompts":"kept","x":[1,2.50,true,null,""]}`},
	}
	for _, c := range cases {
		wantLines(t, c.name, tapped(t, c.in+"\n"), c.want)
	}
}

func TestWireTapUnparsedLine(t *testing.T) {
	for name, in := range map[string]string{
		"[W7] broken":        `{"user_prompt":"zzsecret",`,
		"[W7] escaped name":  `{"user\u005Fprompt":"zzsecret",`,
		"[W7] upper case":    `{"USER_PROMPT":"zzsecret",`,
		"[W7] two values":    `{"a":1} {"user_prompt":"zzsecret"}`,
		"[W7] invalid utf-8": "{\"user_prompt\":\"zzsecret\xff\"}",
		"[W7] not json":      `user_prompt=zzsecret`,
		"[W7] bare CR ends":  "{\"a\":1}\r{\"user_prompt\":\"zzsecret\"}",
	} {
		wantLines(t, name, tapped(t, in+"\n"), "size="+strconv.Itoa(len(in)))
	}
	for name, in := range map[string]string{
		"[W8] broken":     `{"query":"zz",`,
		"[W8] not json":   `hello there`,
		"[W8] two values": `{"a":1} {"b":2}`,
	} {
		wantLines(t, name, tapped(t, in+"\n"), in)
	}
}

func TestWireTapLineFraming(t *testing.T) {
	const (
		in    = "{\"user_prompt\":\"zzsecret\"}\r\n{\"b\":2}\n\n{\"user_prompt\":\"zzsecret\"}"
		clean = `{"user_prompt":"[REDACTED]"}`
	)
	for name, r := range map[string]io.Reader{
		"[W9] one read":        strings.NewReader(in),
		"[W9] a byte per read": iotest.OneByteReader(strings.NewReader(in)),
		"[W11] data with EOF":  iotest.DataErrReader(strings.NewReader(in)),
	} {
		w := captureWire(t)
		tap := tapOf(r)
		if _, err := io.ReadAll(tap); err != nil {
			t.Fatal(err)
		}
		// A second read at the end must not log the last line again.
		_, _ = tap.Read(make([]byte, 8))
		wantLines(t, name+" [W12]", w.got(), clean, `{"b":2}`, clean)
	}
	wantLines(t, "[W11] partial broken tail", tapped(t, "{\"b\":2}\n{\"user_prompt\":\"zzsec"),
		`{"b":2}`, "size=21")
}

func TestWireTapOverLongLine(t *testing.T) {
	line := func(n int) string {
		const head, tail = `{"pad":"`, `","user_prompt":"zzsecret"}`
		return head + strings.Repeat("a", n-len(head)-len(tail)) + tail
	}
	atMax := line(wireTapLineMax)
	wantLines(t, "[W10] at the bound", tapped(t, atMax+"\n"),
		strings.Replace(atMax, `"zzsecret"`, `"[REDACTED]"`, 1))
	for name, n := range map[string]int{"[W10] one over": wireTapLineMax + 1, "[W10] far over": 3 * wireTapLineMax} {
		wantLines(t, name, tapped(t, line(n)+"\n{\"b\":2}\n"), "size="+strconv.Itoa(n), `{"b":2}`)
		wantLines(t, name+" at EOF", tapped(t, line(n)), "size="+strconv.Itoa(n))
	}
	// The secret in the part past the bound, and in the part before it.
	early := `{"user_prompt":"zzsecret","pad":"` + strings.Repeat("a", 2*wireTapLineMax)
	wantLines(t, "[W10] early secret", tapped(t, early+"\n"), "size="+strconv.Itoa(len(early)))

	w := captureWire(t)
	tap := tapOf(strings.NewReader(line(3*wireTapLineMax) + "\n"))
	buf := make([]byte, 4096)
	for {
		_, err := tap.Read(buf)
		if len(tap.line) > wireTapLineMax {
			t.Fatalf("FAIL [W10] the tap holds %d bytes, over its bound", len(tap.line))
		}
		if err != nil {
			break
		}
	}
	wantLines(t, "[W10] small reads", w.got(), "size="+strconv.Itoa(3*wireTapLineMax))
}

type failReader struct {
	data string
	err  error
}

func (f *failReader) Read(p []byte) (int, error) {
	n := copy(p, f.data)
	f.data = f.data[n:]
	if f.data == "" {
		return n, f.err
	}
	return n, nil
}

func TestWireTapPassThrough(t *testing.T) {
	captureWire(t)
	const in = "{\"user_prompt\":\"zzsecret\"}\r\nnot json user_prompt\n\xff\x00tail"
	boom := errors.New("boom")
	direct, viaTap := &failReader{data: in, err: boom}, tapOf(&failReader{data: in, err: boom})
	for i := range 100 {
		a, b := make([]byte, 7), make([]byte, 7)
		an, aerr := direct.Read(a)
		bn, berr := viaTap.Read(b)
		if an != bn || !errors.Is(berr, aerr) || !bytes.Equal(a, b) {
			t.Fatalf("FAIL [W13] read %d: tap (%d, %v, %q), want (%d, %v, %q)", i, bn, berr, b, an, aerr, a)
		}
		if aerr != nil {
			return
		}
	}
	t.Fatal("FAIL [W13] the reader never ended")
}

// signalReader tells when a read has been handed to the pipe under it.
type signalReader struct {
	io.ReadCloser
	entered chan struct{}
}

func (s *signalReader) Read(p []byte) (int, error) {
	s.entered <- struct{}{}
	return s.ReadCloser.Read(p)
}

func TestWireTapCloseDuringRead(t *testing.T) {
	w := captureWire(t)
	pr, pw := io.Pipe()
	sr := &signalReader{ReadCloser: pr, entered: make(chan struct{})}
	tap := &WireTapReader{Rc: sr, Ctx: context.Background()}
	done := make(chan struct{})
	go func() {
		defer close(done)
		buf := make([]byte, 64)
		for {
			if _, err := tap.Read(buf); err != nil {
				return
			}
		}
	}()
	<-sr.entered
	if _, err := pw.Write([]byte(`{"user_prompt":"zzsecret"}`)); err != nil {
		t.Fatal(err)
	}
	<-sr.entered // the line is buffered and the next read is under way
	if err := tap.Close(); err != nil {
		t.Fatal(err)
	}
	<-done
	wantLines(t, "[W14]", w.got(), `{"user_prompt":"[REDACTED]"}`)
}

func TestWireTapLevelChangeMidLine(t *testing.T) {
	w := captureWire(t)
	pr, pw := io.Pipe()
	tap := tapOf(pr)
	feed := func(s string) {
		go func() { _, _ = pw.Write([]byte(s)) }()
		if _, err := io.ReadFull(tap, make([]byte, len(s))); err != nil {
			t.Fatal(err)
		}
	}
	w.level.Set(slog.LevelInfo)
	feed(`{"user_prompt":"zz`)
	w.level.Set(util.LevelTrace)
	feed("secret\"}\n{\"b\":2}\n")
	w.level.Set(slog.LevelInfo)
	feed("{\"c\":3}\n")
	wantLines(t, "[W15]", w.got(), `{"user_prompt":"[REDACTED]"}`, `{"b":2}`)
}

func TestRedactUserPrompt(t *testing.T) {
	const fenced = "[VALIDATION_ERROR]: missing\n```json\n{\"user_prompt\":\"zzsecret\"}\n```"
	for _, c := range []struct{ name, in, want string }{
		{"[W17] stringified payload", `"{\"urn\":\"u\",\"user_prompt\":\"zzsecret\"}"`,
			`"{\"urn\":\"u\",\"user_prompt\":\"[REDACTED]\"}"`},
		{"[W18] no prompt, not json", `{"urn":`, `{"urn":`},
		{"[W18] no prompt, json", `"zzkeep"`, `"zzkeep"`},
		{"[W18] names the prompt, not json", `{"user_prompt":"zzsecret",`,
			"[WITHHELD: 26 bytes name the user prompt]"},
		{"[W19] error text", fenced, "[WITHHELD: " + strconv.Itoa(len(fenced)) + " bytes name the user prompt]"},
	} {
		if got := RedactUserPrompt([]byte(c.in)); got != c.want {
			t.Errorf("FAIL %s: %q, want %q", c.name, got, c.want)
		}
	}
}

type bufferCloser struct{ bytes.Buffer }

func (*bufferCloser) Close() error { return nil }

func TestWireTapWriterRedactsUserPrompt(t *testing.T) {
	w := captureWire(t)
	out := &bufferCloser{}
	tap := &WireTapWriter{Wc: out, Ctx: context.Background()}
	const (
		echo  = "{\"id\":7,\"result\":{\"text\":\"bad: {\\\"user_prompt\\\":\\\"zzsecret\\\"}\"}}\n"
		plain = "{\"id\":8,\"result\":{}}\n"
	)
	for _, frame := range []string{echo, plain} {
		if n, err := tap.Write([]byte(frame)); err != nil || n != len(frame) {
			t.Fatalf("FAIL [W20] write returned (%d, %v)", n, err)
		}
	}
	if out.String() != echo+plain {
		t.Errorf("FAIL [W20] the writer changed the stream: %q", out.String())
	}
	wantLines(t, "[W20]", w.got(), "{\"id\":7,\"result\":{\"text\":\"[REDACTED]\"}}\n", plain)
}
