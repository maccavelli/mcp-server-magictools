package vector

// 0057 D5 (memo half), D30, D37 and PLAN-stage decisions 2 and 3: the query-vector memo, its single flight and its
// last-outcome record. No test waits on a clock: a gated embedder holds a flight open, and a test waits until the
// memo counts every caller as waiting.

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
)

// memoEmbedder records every call. vec, when set, replaces the default deterministic vector; hold, when set,
// returns a channel the call waits on (or its context's end).
type memoEmbedder struct {
	mu    sync.Mutex
	texts []string
	tasks []string
	ctxs  []context.Context
	vec   func(n int, text string) ([]float32, error)
	hold  func(text string) <-chan struct{}
}

func (m *memoEmbedder) Provider() string { return "memo-fake" }

func (m *memoEmbedder) Embed(ctx context.Context, text string) ([]float32, error) {
	m.mu.Lock()
	m.texts = append(m.texts, text)
	task, _ := ctx.Value(ctxKeyTaskType).(string)
	m.tasks = append(m.tasks, task)
	m.ctxs = append(m.ctxs, ctx)
	n, vec, hold := len(m.texts), m.vec, m.hold
	m.mu.Unlock()
	if hold != nil {
		select {
		case <-hold(text):
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	if vec != nil {
		return vec(n, text)
	}
	return textVector(text), nil
}

func (m *memoEmbedder) calls() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.texts)
}

func (m *memoEmbedder) context(i int) context.Context {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.ctxs[i]
}

func textVector(text string) []float32 {
	sum := sha256.Sum256([]byte(text))
	return []float32{float32(sum[0]) + 1, float32(sum[1]) + 1, float32(sum[2]) + 1, float32(sum[3]) + 1}
}

func memoEngine(emb Embedder) *Engine { return NewTestEngine(emb, 4) }

type vecResult struct {
	vec []float32
	err error
}

func ask(ctx context.Context, e *Engine, text string) <-chan vecResult {
	out := make(chan vecResult, 1)
	go func() {
		v, err := e.QueryVector(ctx, text)
		out <- vecResult{v, err}
	}()
	return out
}

// untilWaiting yields until n callers wait on text's flight, or n embed calls have been made (the second exit ends
// the wait when single-flight is broken, so the test fails instead of hanging).
func untilWaiting(e *Engine, emb *memoEmbedder, text string, n int) {
	for e.memoWaiters(text) < n && emb.calls() < n {
		runtime.Gosched()
	}
}

func untilCalls(emb *memoEmbedder, n int) {
	for emb.calls() < n {
		runtime.Gosched()
	}
}

func TestNoDuplicateEmbedWhenFusionEmbeds(t *testing.T) {
	emb := &memoEmbedder{}
	e := memoEngine(emb)
	ctx := context.Background()

	got, err := e.QueryVector(ctx, "  Read The   FILE?? ")
	if err != nil {
		t.Fatalf("FAIL [S1] QueryVector: %v", err)
	}
	if !slices.Equal(emb.texts, []string{"read the file"}) {
		t.Errorf("FAIL [S1] embedded %q, want one call with the normalized text", emb.texts)
	}
	if !slices.Equal(emb.tasks, []string{"RETRIEVAL_QUERY"}) {
		t.Errorf("FAIL [S1] task types %q, want RETRIEVAL_QUERY", emb.tasks)
	}
	want := textVector("read the file")
	if !slices.Equal(got, want) {
		t.Errorf("FAIL [S1] vector = %v, want %v", got, want)
	}
	got[0] = -1
	again, ok := e.MemoVector("read the file")
	if !ok || !slices.Equal(again, want) {
		t.Errorf("FAIL [S1] memo vector = %v ok=%v, want a copy of %v", again, ok, want)
	}
	if _, err := e.SearchWithScores(ctx, "read the file.", 3); err != nil {
		t.Fatalf("FAIL [S1] search: %v", err)
	}
	if n := emb.calls(); n != 1 {
		t.Errorf("FAIL [S1] %d embeds after a memo hit and a search of the same query, want 1", n)
	}
}

func TestRetryReusesVector(t *testing.T) {
	emb := &memoEmbedder{}
	e := memoEngine(emb)
	ctx := context.Background()
	for range 3 {
		if _, err := e.SearchWithScores(ctx, "list the tables", 3); err != nil {
			t.Fatalf("FAIL [S2] search: %v", err)
		}
	}
	if n := emb.calls(); n != 1 {
		t.Errorf("FAIL [S2] %d embeds over three searches of one query, want 1", n)
	}
	if _, err := e.embedMemo(ctx, "RETRIEVAL_DOCUMENT", "list the tables"); err != nil {
		t.Fatalf("FAIL [S13] embedMemo: %v", err)
	}
	if n := emb.calls(); n != 2 {
		t.Errorf("FAIL [S13] %d embeds after another task type, want 2 (a separate key)", n)
	}
}

func TestSingleFlightEmbed(t *testing.T) {
	t.Run("one key", func(t *testing.T) {
		gate := make(chan struct{})
		emb := &memoEmbedder{hold: func(string) <-chan struct{} { return gate }}
		e := memoEngine(emb)
		const callers = 8
		var results []<-chan vecResult
		for i := range callers {
			results = append(results, ask(context.Background(), e, "find a tool"+strings.Repeat("?", i)))
		}
		untilWaiting(e, emb, "find a tool", callers)
		close(gate)
		for i, ch := range results {
			r := <-ch
			if r.err != nil || !slices.Equal(r.vec, textVector("find a tool")) {
				t.Errorf("FAIL [S3] caller %d got %v, %v", i, r.vec, r.err)
			}
		}
		if n := emb.calls(); n != 1 {
			t.Errorf("FAIL [S3] %d embeds for %d concurrent callers, want 1", n, callers)
		}
	})
	t.Run("different keys", func(t *testing.T) {
		gate := make(chan struct{})
		emb := &memoEmbedder{hold: func(string) <-chan struct{} { return gate }}
		e := memoEngine(emb)
		a := ask(context.Background(), e, "alpha")
		untilCalls(emb, 1)
		b := ask(context.Background(), e, "beta")
		for e.memoWaiters("beta") < 1 {
			runtime.Gosched()
		}
		close(gate)
		ra, rb := <-a, <-b
		if ra.err != nil || rb.err != nil {
			t.Fatalf("FAIL [S4] errors %v, %v", ra.err, rb.err)
		}
		if !slices.Equal(ra.vec, textVector("alpha")) || !slices.Equal(rb.vec, textVector("beta")) {
			t.Errorf("FAIL [S4] vectors %v, %v: each key must get its own", ra.vec, rb.vec)
		}
		if n := emb.calls(); n != 2 {
			t.Errorf("FAIL [S4] %d embeds for two keys, want 2", n)
		}
	})
}

func TestEmbedErrorNotMemoized(t *testing.T) {
	ctx := context.Background()
	boom := errors.New("provider down")
	t.Run("error then retry", func(t *testing.T) {
		gate := make(chan struct{})
		emb := &memoEmbedder{
			hold: func(string) <-chan struct{} { return gate },
			vec: func(n int, text string) ([]float32, error) {
				if n == 1 {
					return nil, boom
				}
				return textVector(text), nil
			},
		}
		e := memoEngine(emb)
		a, b := ask(ctx, e, "q"), ask(ctx, e, "q")
		untilWaiting(e, emb, "q", 2)
		close(gate)
		for _, ch := range []<-chan vecResult{a, b} {
			if r := <-ch; !errors.Is(r.err, boom) {
				t.Errorf("FAIL [S5] waiter got %v, want the embed error", r.err)
			}
		}
		if _, ok := e.MemoVector("q"); ok {
			t.Error("FAIL [S5] a failed embed was memoized")
		}
		if !e.QueryEmbedFailed("q") {
			t.Error("FAIL [S5] the failure is not in the last-outcome table")
		}
		if _, err := e.QueryVector(ctx, "q"); err != nil {
			t.Fatalf("FAIL [S6] retry: %v", err)
		}
		if n := emb.calls(); n != 2 {
			t.Errorf("FAIL [S6] %d embeds, want the retry to embed again (2)", n)
		}
		if e.QueryEmbedFailed("q") {
			t.Error("FAIL [S6] success did not clear the recorded failure")
		}
	})
	t.Run("unusable vectors", func(t *testing.T) {
		for name, bad := range map[string][]float32{"none": nil, "empty": {}, "wrong size": {1, 2}} {
			emb := &memoEmbedder{vec: func(int, string) ([]float32, error) { return bad, nil }}
			e := memoEngine(emb)
			if _, err := e.QueryVector(ctx, "q"); err == nil {
				t.Errorf("FAIL [S7] %s: no error", name)
			}
			if _, ok := e.MemoVector("q"); ok {
				t.Errorf("FAIL [S7] %s: memoized", name)
			}
			_, _ = e.QueryVector(ctx, "q")
			if n := emb.calls(); n != 2 {
				t.Errorf("FAIL [S7] %s: %d embeds over two calls, want 2", name, n)
			}
		}
	})
	t.Run("panic", func(t *testing.T) {
		emb := &memoEmbedder{vec: func(int, string) ([]float32, error) { panic("embedder blew up") }}
		e := memoEngine(emb)
		if escaped := runFlightPanic(e); escaped != nil {
			t.Fatalf("FAIL [S5] the embedder's panic left runFlight: %v", escaped)
		}
		if _, err := e.QueryVector(ctx, "q"); err == nil {
			t.Error("FAIL [S5] an embedder panic gave no error")
		}
		if !e.QueryEmbedFailed("q") {
			t.Error("FAIL [S5] an embedder panic is not recorded as a failure")
		}
	})
}

// runFlightPanic runs one flight on the test's own goroutine and returns the panic that leaves it, nil for none.
func runFlightPanic(e *Engine) (escaped any) {
	defer func() { escaped = recover() }()
	e.memo.mu.Lock()
	e.memo.initHeld() // QueryVector does this before it starts a flight
	e.memo.mu.Unlock()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	_, _ = e.runFlight(memoKey{}, &flight{ctx: ctx, cancel: cancel}, queryTaskType, "direct")
	return nil
}

func TestCancelledCallerLeavesFlight(t *testing.T) {
	t.Run("one of two", func(t *testing.T) {
		gate := make(chan struct{})
		emb := &memoEmbedder{hold: func(string) <-chan struct{} { return gate }}
		e := memoEngine(emb)
		ctxA, cancelA := context.WithCancel(context.Background())
		defer cancelA()
		a := ask(ctxA, e, "q")
		untilCalls(emb, 1)
		b := ask(context.Background(), e, "q")
		untilWaiting(e, emb, "q", 2)
		cancelA()
		if r := <-a; !errors.Is(r.err, context.Canceled) {
			t.Errorf("FAIL [S8] cancelled caller got %v, want context.Canceled", r.err)
		}
		if err := emb.context(0).Err(); err != nil {
			t.Errorf("FAIL [S8] the shared embed was cancelled while a caller still waits: %v", err)
		}
		close(gate)
		if r := <-b; r.err != nil || !slices.Equal(r.vec, textVector("q")) {
			t.Errorf("FAIL [S8] remaining caller got %v, %v", r.vec, r.err)
		}
		if n := emb.calls(); n != 1 {
			t.Errorf("FAIL [S8] %d embeds, want 1", n)
		}
	})
	t.Run("all of them", func(t *testing.T) {
		gate := make(chan struct{})
		defer close(gate)
		release := make(chan struct{})
		close(release)
		emb := &memoEmbedder{}
		emb.hold = func(string) <-chan struct{} {
			if emb.calls() == 1 {
				return gate
			}
			return release
		}
		e := memoEngine(emb)
		ctx, cancel := context.WithCancel(context.Background())
		a, b := ask(ctx, e, "q"), ask(ctx, e, "q")
		untilWaiting(e, emb, "q", 2)
		untilCalls(emb, 1)
		cancel()
		for _, ch := range []<-chan vecResult{a, b} {
			if r := <-ch; !errors.Is(r.err, context.Canceled) {
				t.Errorf("FAIL [S9] caller got %v, want context.Canceled", r.err)
			}
		}
		if emb.context(0).Err() == nil {
			t.Error("FAIL [S9] every caller left and the shared embed was not cancelled")
		}
		if e.QueryEmbedFailed("q") {
			t.Error("FAIL [S9] an abandoned embed was recorded as a failure")
		}
		if _, err := e.QueryVector(context.Background(), "q"); err != nil {
			t.Fatalf("FAIL [S9] next call: %v", err)
		}
		if n := emb.calls(); n != 2 {
			t.Errorf("FAIL [S9] %d embeds, want the next call to start a new one (2)", n)
		}
	})
}

func TestMemoEviction(t *testing.T) {
	ctx := context.Background()
	emb := &memoEmbedder{vec: func(_ int, text string) ([]float32, error) {
		if strings.HasPrefix(text, "bad") {
			return nil, errors.New("down")
		}
		return textVector(text), nil
	}}
	e := memoEngine(emb)
	_, _ = e.QueryVector(ctx, "bad 0")
	for i := range 513 {
		if _, err := e.QueryVector(ctx, fmt.Sprintf("key %d", i)); err != nil {
			t.Fatalf("FAIL [S10] key %d: %v", i, err)
		}
	}
	before := emb.calls()
	_, _ = e.QueryVector(ctx, "key 512")
	_, _ = e.QueryVector(ctx, "key 1")
	if got := emb.calls(); got != before {
		t.Errorf("FAIL [S10] the 512 most recent keys must be kept: %d new embeds", got-before)
	}
	_, _ = e.QueryVector(ctx, "key 0")
	if got := emb.calls(); got != before+1 {
		t.Errorf("FAIL [S10] the least recently used key was not evicted: %d new embeds, want 1", got-before)
	}
	for i := 1; i <= 512; i++ {
		_, _ = e.QueryVector(ctx, fmt.Sprintf("bad %d", i))
	}
	if e.QueryEmbedFailed("bad 0") || !e.QueryEmbedFailed("bad 512") {
		t.Errorf("FAIL [S10] the last-outcome table is not bounded at 512: oldest %v, newest %v",
			e.QueryEmbedFailed("bad 0"), e.QueryEmbedFailed("bad 512"))
	}
}

func TestMemoInvalidatedOnModelChange(t *testing.T) {
	ctx := context.Background()
	if newMemoKey("a", queryTaskType, "q") == newMemoKey("b", queryTaskType, "q") {
		t.Error("FAIL [S11] the sentinel is not part of the memo key")
	}
	t.Run("idle", func(t *testing.T) {
		emb := &memoEmbedder{vec: func(_ int, text string) ([]float32, error) {
			if text == "bad" {
				return nil, errors.New("down")
			}
			return textVector(text), nil
		}}
		e := memoEngine(emb)
		e.SetSentinel("model-a")
		_, _ = e.QueryVector(ctx, "q")
		_, _ = e.QueryVector(ctx, "bad")
		e.SetSentinel("model-a")
		if _, ok := e.MemoVector("q"); !ok {
			t.Error("FAIL [S11] an unchanged sentinel cleared the memo")
		}
		e.SetSentinel("model-b")
		if _, ok := e.MemoVector("q"); ok {
			t.Error("FAIL [S11] the memo survived a model change")
		}
		if e.QueryEmbedFailed("bad") {
			t.Error("FAIL [S11] the last-outcome table survived a model change")
		}
		e.SetSentinel("model-a")
		if _, ok := e.MemoVector("q"); ok {
			t.Error("FAIL [S11] changing back found the old vector: the memo was not cleared")
		}
	})
	t.Run("during a flight", func(t *testing.T) {
		gate := make(chan struct{})
		emb := &memoEmbedder{hold: func(string) <-chan struct{} { return gate }}
		e := memoEngine(emb)
		e.SetSentinel("model-a")
		a := ask(ctx, e, "q")
		untilCalls(emb, 1)
		e.SetSentinel("model-b")
		close(gate)
		if r := <-a; r.err != nil || !slices.Equal(r.vec, textVector("q")) {
			t.Errorf("FAIL [S12] the flight's caller got %v, %v", r.vec, r.err)
		}
		if n := e.memo.vectors.Len(); n != 0 {
			t.Errorf("FAIL [S12] a flight that straddled a model change was stored: %d entries", n)
		}
	})
}

// TestUserPromptVectorFromMemo (D37): the memo serves the prompt again, and neither its keys nor its values hold
// the text.
func TestUserPromptVectorFromMemo(t *testing.T) {
	emb := &memoEmbedder{}
	e := memoEngine(emb)
	ctx := context.Background()
	const prompt = "zzprompt open the deployment notes"
	for range 2 {
		if _, err := e.QueryVector(ctx, prompt); err != nil {
			t.Fatalf("FAIL [P6] QueryVector: %v", err)
		}
	}
	if n := emb.calls(); n != 1 {
		t.Errorf("FAIL [P6] %d embeds for one prompt twice, want 1", n)
	}
	keys := e.memo.vectors.Keys()
	if len(keys) != 1 {
		t.Fatalf("FAIL [P6] %d memo entries, want 1", len(keys))
	}
	vec, _ := e.memo.vectors.Peek(keys[0])
	for _, word := range []string{"zzprompt", "deployment", "notes"} {
		if strings.Contains(string(keys[0][:]), word) || strings.Contains(fmt.Sprint(vec), word) {
			t.Errorf("FAIL [P6] the memo holds the text %q", word)
		}
	}
}

// TestPunctuationOnlyQueryKeptUnstripped is owner ruling OPEN-1 (2026-12-29), "Keep it unstripped": normalization
// applies only where it leaves a non-empty query.
func TestPunctuationOnlyQueryKeptUnstripped(t *testing.T) {
	for in, want := range map[string]string{
		"?": "?", "??": "??", " ?  ! ": "? !", "   ": "   ", "": "",
		"  Read   The File ?! ": "read the file", "foo ?": "foo", "a.b": "a.b", "Srv:Tool.": "srv:tool",
	} {
		if got := NormalizeQuery(in); got != want {
			t.Errorf("FAIL [S15,S16] NormalizeQuery(%q) = %q, want %q", in, got, want)
		}
	}
	emb := &memoEmbedder{}
	e := memoEngine(emb)
	ctx := context.Background()
	_, _ = e.QueryVector(ctx, "?")
	_, _ = e.QueryVector(ctx, "??")
	if !slices.Equal(emb.texts, []string{"?", "??"}) {
		t.Errorf("FAIL [S16] embedded %q, want ? and ?? as typed, one each", emb.texts)
	}
}
