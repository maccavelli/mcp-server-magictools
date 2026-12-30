package handler

// 0057 D5, D7, D30, D37 at the handler: one query vector per align call, the normalized align cache key, PRF in
// vector space, and the user prompt. Each test sets its own vector engine with a counting embedder.

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"unicode/utf8"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/maccavelli/mcp-server-magictools/internal/db"
	"github.com/maccavelli/mcp-server-magictools/internal/telemetry"
	"github.com/maccavelli/mcp-server-magictools/internal/util"
	"github.com/maccavelli/mcp-server-magictools/internal/vector"
)

const oneVectorDims = 32

// countingEmbedder is a deterministic bag-of-words embedder that records every text it is asked for.
type countingEmbedder struct {
	mu    sync.Mutex
	texts []string
	fail  func(text string) error
	hold  func(ctx context.Context, text string) error
}

func (c *countingEmbedder) Provider() string { return "counting-fake" }

func (c *countingEmbedder) Embed(ctx context.Context, text string) ([]float32, error) {
	c.mu.Lock()
	c.texts = append(c.texts, text)
	fail, hold := c.fail, c.hold
	c.mu.Unlock()
	if hold != nil {
		if err := hold(ctx, text); err != nil {
			return nil, err
		}
	}
	if fail != nil {
		if err := fail(text); err != nil {
			return nil, err
		}
	}
	out := make([]float32, oneVectorDims)
	for word := range strings.FieldsSeq(strings.ToLower(text)) {
		sum := sha256.Sum256([]byte(word))
		for j := range 4 {
			out[int(sum[j])%oneVectorDims]++
		}
	}
	var norm float64
	for _, v := range out {
		norm += float64(v * v)
	}
	if norm == 0 {
		out[0], norm = 1, 1
	}
	for i := range out {
		out[i] = float32(float64(out[i]) / math.Sqrt(norm))
	}
	return out, nil
}

func (c *countingEmbedder) seen() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return slices.Clone(c.texts)
}

func (c *countingEmbedder) reset() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.texts = nil
}

var oneVectorTools = []*db.ToolRecord{
	{URN: "fs:read_file", Name: "read_file", Server: "fs", Category: "files",
		Description: "read file contents from disk storage"},
	{URN: "fs:write_file", Name: "write_file", Server: "fs", Category: "files",
		Description: "write file contents onto disk storage"},
	{URN: "git:show_log", Name: "show_log", Server: "git", Category: "vcs",
		Description: "show commit history of a repository"},
}

// newOneVectorHandler is a handler over oneVectorTools with a fresh vector engine, learning in shadow mode and PRF
// never skipped. The embedder's record starts empty.
func newOneVectorHandler(t *testing.T) (*OrchestratorHandler, *countingEmbedder) {
	t.Helper()
	h, store, _, tmpDir := newTestHandler(t)
	emb := &countingEmbedder{}
	prev := vector.GlobalEngine
	vector.GlobalEngine = vector.NewTestEngine(emb, oneVectorDims)
	t.Cleanup(func() {
		vector.GlobalEngine = prev
		store.Close()
		os.RemoveAll(tmpDir)
	})
	h.Config.Intelligence.VectorEnabled = true
	h.Config.Learning.Mode = "shadow"
	h.Config.PRFConfidenceSkip = 0
	for _, tool := range oneVectorTools {
		copied := *tool
		if err := store.SaveTool(&copied); err != nil {
			t.Fatal(err)
		}
		if err := vector.GlobalEngine.UpsertDocument(context.Background(), tool.URN, tool.Description, tool.URN); err != nil {
			t.Fatal(err)
		}
	}
	emb.reset()
	return h, emb
}

// noWait makes align return without waiting for the prompt's embed.
const noWait = true

// align runs one align_tools call with args and, when metaPrompt is not nil, _meta["magictools/user_prompt"]. It
// then waits for the prompt's embed, which the call itself does not, unless noWait is given.
func align(t *testing.T, h *OrchestratorHandler, args map[string]any, metaPrompt any, opts ...bool) *mcp.CallToolResult {
	t.Helper()
	raw, err := json.Marshal(args)
	if err != nil {
		t.Fatal(err)
	}
	params := &mcp.CallToolParamsRaw{Name: "align_tools", Arguments: raw}
	if metaPrompt != nil {
		params.Meta = mcp.Meta{"magictools/user_prompt": metaPrompt}
	}
	res, err := h.AlignTools(context.Background(), &mcp.CallToolRequest{Params: params})
	if err != nil {
		t.Fatalf("AlignTools: %v", err)
	}
	if len(opts) == 0 {
		h.promptEmbeds.wg.Wait()
	}
	return res
}

func resultText(res *mcp.CallToolResult) string {
	var out strings.Builder
	for _, c := range res.Content {
		if tc, ok := c.(*mcp.TextContent); ok {
			out.WriteString(tc.Text)
		}
	}
	return out.String()
}

// without drops the query's own embeds, leaving the prompt's.
func without(texts []string, queries ...string) []string {
	return slices.DeleteFunc(texts, func(s string) bool { return slices.Contains(queries, s) })
}

func TestAlignCacheKeyNormalized(t *testing.T) {
	h, _ := newOneVectorHandler(t)
	key := func(q string) string { return alignBuildCacheKey(h, &alignToolsInput{Query: q}, true) }
	want := key("read the file")
	for _, q := range []string{"Read The File", "  read the file  ", "read   the\tfile", "read the file?!", "read the file .;:,"} {
		if got := key(q); got != want {
			t.Errorf("FAIL [S15] key(%q) = %q, want the key of \"read the file\"", q, got)
		}
	}
	distinct := []string{"read the files", "read.the file", "?", "??", "???", ""}
	seen := map[string]string{want: "read the file"}
	for _, q := range distinct {
		if other, dup := seen[key(q)]; dup {
			t.Errorf("FAIL [S16] %q and %q share one cache key", q, other)
		}
		seen[key(q)] = q
	}
}

func TestNoDuplicateEmbedWhenFusionEmbeds(t *testing.T) {
	h, emb := newOneVectorHandler(t)
	align(t, h, map[string]any{"query": "Read the file contents?", "server_name": "fs"}, nil)
	if got := emb.seen(); !slices.Equal(got, []string{"read the file contents"}) {
		t.Errorf("FAIL [S1] one align call embedded %q, want the normalized query once", got)
	}
	if _, ok := vector.GlobalEngine.MemoVector("read the file contents"); !ok {
		t.Error("FAIL [S1] the search's query embed did not fill the memo")
	}
}

func TestRetryReusesVector(t *testing.T) {
	h, emb := newOneVectorHandler(t)
	ctx := context.Background()
	args := &alignToolsInput{Query: "read the file contents", ServerName: "git"}
	if _, err := h.alignBleveSearch(ctx, args, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := h.alignRetryUnconstrainedSearch(ctx, args, "git", nil); err != nil {
		t.Fatal(err)
	}
	if got := emb.seen(); len(got) != 1 {
		t.Errorf("FAIL [S2] a search and its unconstrained retry embedded %q, want one embed", got)
	}
}

func TestPRFVectorSpaceNoSecondEmbed(t *testing.T) {
	const query = "read the file contents"
	t.Run("expanded search", func(t *testing.T) {
		h, emb := newOneVectorHandler(t)
		before := telemetry.SearchMetrics.VectorSearches.Load()
		align(t, h, map[string]any{"query": query, "server_name": "fs"}, nil)
		if n := telemetry.SearchMetrics.VectorSearches.Load() - before; n != 2 {
			t.Fatalf("FAIL [S17] %d vector searches, want 2 (the search and its expansion)", n)
		}
		if got := emb.seen(); !slices.Equal(got, []string{query}) {
			t.Errorf("FAIL [S17] embedded %q, want the query alone: expansion embeds nothing", got)
		}
		q, ok := vector.GlobalEngine.MemoVector(query)
		if !ok {
			t.Fatal("FAIL [S17] no memoized query vector")
		}
		results := []*db.ToolRecord{
			{URN: "fs:read_file"}, {URN: "magictools:native"}, {URN: "fs:write_file"}, {URN: "git:show_log"},
		}
		var top [][]float32
		for _, urn := range []string{"fs:read_file", "fs:write_file"} {
			v, ok := vector.GlobalEngine.ActiveVector(urn)
			if !ok {
				t.Fatalf("no graph vector for %s", urn)
			}
			top = append(top, v)
		}
		want := vector.ExpandQueryVector(q, vector.PRFBeta, top)
		got := h.prfQueryVector(query, results)
		if !slices.Equal(got, want) || slices.Equal(got, q) {
			t.Errorf("FAIL [S17,S18] PRF vector = %v\nwant the query moved toward the top three's graph vectors %v", got, want)
		}
	})
	t.Run("no query vector", func(t *testing.T) {
		h, emb := newOneVectorHandler(t)
		emb.fail = func(string) error { return errors.New("provider down") }
		before := telemetry.SearchMetrics.VectorSearches.Load()
		res := align(t, h, map[string]any{"query": query, "server_name": "fs"}, nil)
		if got := emb.seen(); len(got) != 1 {
			t.Errorf("FAIL [S19] embedded %q after the search's embed failed, want that one attempt only", got)
		}
		if n := telemetry.SearchMetrics.VectorSearches.Load() - before; n != 0 {
			t.Errorf("FAIL [S19] %d vector searches with no query vector, want 0", n)
		}
		if !strings.Contains(resultText(res), "fs:read_file") {
			t.Error("FAIL [S19] the lexical search returned nothing")
		}
		if h.prfQueryVector(query, []*db.ToolRecord{{URN: "fs:read_file"}}) != nil {
			t.Error("FAIL [S19] PRF made a query vector out of none")
		}
	})
}

// TestNoPromptMetaNoBehaviorChange: without a prompt an align call embeds only its query (D7).
func TestNoPromptMetaNoBehaviorChange(t *testing.T) {
	h, emb := newOneVectorHandler(t)
	req := map[string]any{"query": "read the file contents", "server_name": "fs"}
	plain := resultText(align(t, h, req, nil))
	if got := emb.seen(); !slices.Equal(got, []string{"read the file contents"}) {
		t.Errorf("FAIL [P1] a call with no prompt embedded %q, want the query alone", got)
	}
	for _, empty := range []any{"", "   ", 42, map[string]any{"a": "b"}} {
		h, emb := newOneVectorHandler(t)
		got := resultText(align(t, h, map[string]any{"query": "read the file contents", "server_name": "fs",
			"user_prompt": " "}, empty))
		if seen := emb.seen(); !slices.Equal(seen, []string{"read the file contents"}) {
			t.Errorf("FAIL [P3] a blank argument and _meta %#v embedded %q, want the query alone", empty, seen)
		}
		if stripCorrelation(got) != stripCorrelation(plain) {
			t.Errorf("FAIL [P1] the response changed with _meta %#v", empty)
		}
	}
}

// stripCorrelation drops the response's per-call correlation id.
func stripCorrelation(text string) string {
	lines := strings.Split(text, "\n")
	lines = slices.DeleteFunc(lines, func(l string) bool { return strings.Contains(l, "proxy_correlation_id") })
	return strings.Join(lines, "\n")
}

func TestUserPromptOverridesQuery(t *testing.T) {
	const query = "read the file contents"
	cases := []struct {
		name      string
		arg, meta any
		want      string
	}{
		{"argument over meta", "from the argument", "from the meta", "from the argument"},
		{"meta alone", nil, "from the meta", "from the meta"},
		{"blank argument", "  \t ", "from the meta", "from the meta"},
		{"argument alone", "from the argument", nil, "from the argument"},
		{"meta of another type", "from the argument", 7, "from the argument"},
	}
	for _, tc := range cases {
		h, emb := newOneVectorHandler(t)
		args := map[string]any{"query": query, "server_name": "fs"}
		if tc.arg != nil {
			args["user_prompt"] = tc.arg
		}
		align(t, h, args, tc.meta)
		if got := without(emb.seen(), query); !slices.Equal(got, []string{tc.want}) {
			t.Errorf("FAIL [P2,P3] %s: prompt embeds %q, want [%q]", tc.name, got, tc.want)
		}
	}
	h, _ := newOneVectorHandler(t)
	for _, it := range h.InternalTools {
		if it.Name != "align_tools" {
			continue
		}
		props := mapFrom(mapFrom(it.InputSchema)["properties"])
		if mapFrom(props["user_prompt"])["type"] != "string" {
			t.Error("FAIL [P2] the align_tools schema does not declare a string user_prompt")
		}
		return
	}
	t.Error("FAIL [P2] no align_tools in the inventory")
}

func TestUserPromptOverCapTruncated(t *testing.T) {
	// 1,021 bytes, then a four-byte rune across the 1,024 cap, then more.
	long := strings.Repeat("a", 1021) + "\U0001F600" + strings.Repeat("b", 50)
	exact := strings.Repeat("c", 1024)
	for name, tc := range map[string]struct{ in, want string }{
		"rune across the cap": {long, strings.Repeat("a", 1021)},
		"at the cap":          {exact, exact},
		"one over":            {exact + "d", exact},
	} {
		for _, source := range []string{"argument", "meta"} {
			h, emb := newOneVectorHandler(t)
			args := map[string]any{"query": "fs:read_file"}
			var meta any
			if source == "meta" {
				meta = tc.in
			} else {
				args["user_prompt"] = tc.in
			}
			align(t, h, args, meta)
			got := emb.seen()
			if len(got) != 1 || got[0] != tc.want || !utf8.ValidString(got[0]) {
				t.Errorf("FAIL [P4] %s from the %s: embedded %d texts, first of %d bytes, want %d bytes",
					name, source, len(got), len(strings.Join(got, "")), len(tc.want))
			}
		}
	}
}

func TestUserPromptEmbeddedOncePerAlignCall(t *testing.T) {
	const query = "read the file contents"
	t.Run("searched, cached and fast paths", func(t *testing.T) {
		h, emb := newOneVectorHandler(t)
		calls := []struct {
			name, query, prompt string
		}{
			{"searched", query, "prompt one"},
			{"align cache hit", query, "prompt two"},
			{"URN fast path", "fs:read_file", "prompt three"},
			{"internal exact match", "align_tools", "prompt four"},
		}
		for _, c := range calls {
			emb.reset()
			align(t, h, map[string]any{"query": c.query, "server_name": "fs", "user_prompt": c.prompt}, nil)
			got := slices.DeleteFunc(emb.seen(), func(s string) bool { return !strings.HasPrefix(s, "prompt ") })
			if !slices.Equal(got, []string{c.prompt}) {
				t.Errorf("FAIL [P5] %s: prompt embeds %q, want [%q]", c.name, got, c.prompt)
			}
		}
	})
	t.Run("prompt embed fails", func(t *testing.T) {
		h, emb := newOneVectorHandler(t)
		emb.fail = func(text string) error {
			if strings.HasPrefix(text, "prompt") {
				return errors.New("provider down")
			}
			return nil
		}
		res := align(t, h, map[string]any{"query": query, "server_name": "fs", "user_prompt": "prompt x"}, nil)
		if res.IsError || !strings.Contains(resultText(res), "fs:read_file") {
			t.Errorf("FAIL [P7] a failed prompt embed changed the align result: %s", resultText(res))
		}
		if !vector.GlobalEngine.QueryEmbedFailed("prompt x") || vector.GlobalEngine.QueryEmbedFailed(query) {
			t.Error("FAIL [P7] the failure is not recorded under the prompt's own key")
		}
		if n := len(without(emb.seen(), query)); n != 1 {
			t.Errorf("FAIL [P7] %d prompt embeds, want 1", n)
		}
	})
	t.Run("refused call", func(t *testing.T) {
		h, emb := newOneVectorHandler(t)
		res := align(t, h, map[string]any{"query": "  ", "user_prompt": "prompt y"}, "prompt z")
		if !res.IsError || len(emb.seen()) != 0 {
			t.Errorf("FAIL [P8] a refused call embedded %q (error result %v)", emb.seen(), res.IsError)
		}
	})
}

func TestUserPromptVectorFromMemo(t *testing.T) {
	h, emb := newOneVectorHandler(t)
	for range 3 {
		align(t, h, map[string]any{"query": "fs:read_file", "user_prompt": "Open The Config, please."}, nil)
	}
	if got := emb.seen(); !slices.Equal(got, []string{"open the config, please"}) {
		t.Errorf("FAIL [P6] three calls with one prompt embedded %q, want one embed", got)
	}
	want, _ := (&countingEmbedder{}).Embed(context.Background(), "open the config, please")
	got, ok := vector.GlobalEngine.MemoVector("Open The Config, please.")
	if !ok || !slices.Equal(got, want) {
		t.Errorf("FAIL [P6] the prompt's vector is not in the memo under the prompt's key: %v", ok)
	}
}

// TestUserPromptIgnoredWhenLearningInactive is owner ruling OPEN-2 (2026-12-29), "Only when learning is active":
// with D2's gate closed the prompt is not embedded, logged, traced or stored.
func TestUserPromptIgnoredWhenLearningInactive(t *testing.T) {
	for name, close := range map[string]func(*OrchestratorHandler){
		"mode off":        func(h *OrchestratorHandler) { h.Config.Learning.Mode = "off" },
		"vector disabled": func(h *OrchestratorHandler) { h.Config.Intelligence.VectorEnabled = false },
	} {
		h, emb := newOneVectorHandler(t)
		close(h)
		logs := captureLogs(t)
		align(t, h, map[string]any{"query": "read the file contents", "server_name": "fs",
			"user_prompt": "zzargsentinel"}, "zzmetasentinel")
		if got := without(emb.seen(), "read the file contents"); len(got) != 0 {
			t.Errorf("FAIL [P9] %s: prompt embeds %q, want none", name, got)
		}
		for _, secret := range []string{"zzargsentinel", "zzmetasentinel"} {
			if strings.Contains(logs.String(), secret) {
				t.Errorf("FAIL [P9] %s: the prompt %q was logged", name, secret)
			}
			if _, ok := vector.GlobalEngine.MemoVector(secret); ok {
				t.Errorf("FAIL [P9] %s: the prompt %q is in the memo", name, secret)
			}
		}
	}
}

// lockedBuffer is a log sink background goroutines may write to.
type lockedBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (l *lockedBuffer) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Write(p)
}

func (l *lockedBuffer) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.String()
}

// captureLogs sends the default logger, at TRACE, into a buffer until the test ends.
func captureLogs(t *testing.T) *lockedBuffer {
	t.Helper()
	buf := &lockedBuffer{}
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(buf, &slog.HandlerOptions{Level: util.LevelTrace})))
	t.Cleanup(func() { slog.SetDefault(prev) })
	return buf
}

func TestUserPromptNeverLogged(t *testing.T) {
	h, emb := newOneVectorHandler(t)
	emb.fail = func(text string) error {
		if strings.Contains(text, "zzfail") {
			return fmt.Errorf("provider rejected input %q", text)
		}
		return nil
	}
	logs := captureLogs(t)
	const query = "read the file contents"
	align(t, h, map[string]any{"query": query, "server_name": "fs", "user_prompt": "zzargsentinel"}, "zzmetasentinel")
	align(t, h, map[string]any{"query": query, "user_prompt": "zzfailsentinel"}, nil)
	align(t, h, map[string]any{"query": query, "server_name": "fs"}, "zzmetaonly")
	align(t, h, map[string]any{"query": query, "arguments": map[string]any{"a": 1}, "user_prompt": "zzinline"}, nil)
	if !strings.Contains(logs.String(), "align_tools entry") {
		t.Fatal("FAIL [P10] the capture holds no align_tools trace line")
	}
	for _, secret := range []string{"zzargsentinel", "zzmetasentinel", "zzfailsentinel", "zzmetaonly", "zzinline"} {
		if strings.Contains(strings.ToLower(logs.String()), secret) {
			t.Errorf("FAIL [P10] the log holds the prompt %q", secret)
		}
	}
}

func TestUserPromptNeverInTrace(t *testing.T) {
	h, _ := newOneVectorHandler(t)
	const query = "read the file contents"
	res := align(t, h, map[string]any{"query": query, "server_name": "fs", "user_prompt": "zztracesentinel"}, nil)
	trace, err := json.Marshal(telemetry.SearchMetrics.LastQueryTrace.Load())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(trace), "read the file") {
		t.Fatalf("FAIL [P10] the last query trace is not this call's: %s", trace)
	}
	collisions, err := json.Marshal(telemetry.Collisions.Snapshot())
	if err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{
		"SearchQueryTrace": string(trace),
		"collision ring":   string(collisions),
		"align cache keys": strings.Join(h.AlignCache.Keys(), "\n"),
		"response":         resultText(res),
	} {
		if strings.Contains(strings.ToLower(text), "zztracesentinel") {
			t.Errorf("FAIL [P10] the %s holds the prompt: %s", name, text)
		}
	}
}
