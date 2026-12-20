package hfsc

import (
	"bytes"
	"context"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// envReaders are the calls that read the process environment (section 2, row
// L1). Only the functions in envAllowed may make them.
var envReaders = map[string]bool{
	"os.Getenv": true, "os.LookupEnv": true, "os.Environ": true, "os.UserCacheDir": true,
	"os.UserHomeDir": true, "os.UserConfigDir": true, "os.TempDir": true, "user.Current": true,
}

// envAllowed: DefaultRoot's seam, and the janitor's os.TempDir for row S14.
var envAllowed = map[string]bool{"osRootEnv": true, "defaultHooks": true}

// TestNoImportSideEffects (row L1): no package under fleet/hfsc has an init
// function, a package-level variable initialised by a call other than
// errors.New, a goroutine started at package level, or an environment read
// outside the named seams.
func TestNoImportSideEffects(t *testing.T) {
	err := filepath.WalkDir(".", func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		f, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if err != nil {
			return err
		}
		checkFileSideEffects(t, path, f)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func selectorName(e ast.Expr) string {
	sel, ok := e.(*ast.SelectorExpr)
	if !ok {
		return ""
	}
	id, ok := sel.X.(*ast.Ident)
	if !ok {
		return ""
	}
	return id.Name + "." + sel.Sel.Name
}

func checkFileSideEffects(t *testing.T, path string, f *ast.File) {
	for _, decl := range f.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			if d.Recv == nil && d.Name.Name == "init" {
				t.Errorf("%s: an init function", path)
			}
			if envAllowed[d.Name.Name] && d.Recv == nil {
				continue
			}
			ast.Inspect(d, func(n ast.Node) bool {
				if c, ok := n.(*ast.CallExpr); ok && envReaders[selectorName(c.Fun)] {
					t.Errorf("%s: %s reads the environment (%s)", path, d.Name.Name, selectorName(c.Fun))
				}
				return true
			})
		case *ast.GenDecl:
			if d.Tok != token.VAR {
				continue
			}
			ast.Inspect(d, func(n ast.Node) bool {
				switch x := n.(type) {
				case *ast.CallExpr:
					if name := selectorName(x.Fun); name != "errors.New" {
						t.Errorf("%s: a package-level variable initialised by a call (%s)", path, name)
					}
				case *ast.FuncLit:
					t.Errorf("%s: a package-level function literal", path)
					return false
				}
				return true
			})
		}
	}
}

// TestShutdownDrains (row L2, race): Shutdown aborts uploads and drains leases
// to its deadline; Close is idempotent; a second Run returns ErrRunning.
func TestShutdownDrains(t *testing.T) {
	running := make(chan struct{}, 1)
	s, _ := newTestStore(t, func(e *storeEnv) { e.hooks.running = func() { running <- struct{}{} } })
	runErr := make(chan error, 1)
	go func() { runErr <- s.Run(context.Background()) }()
	<-running
	var second error
	within(t, 10*time.Second, "the second Run", func() { second = s.Run(context.Background()) })
	if !errors.Is(second, ErrRunning) {
		t.Fatalf("second Run = %v, want ErrRunning", second)
	}
	r := ingest(t, s, []byte("leased content"), textSpec(t))
	held, err := s.Open(context.Background(), r.Publication.ID)
	if err != nil {
		t.Fatal(err)
	}
	var ups []Upload
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		u, err := s.Create(context.Background(), textSpec(t))
		if err != nil {
			t.Fatal(err)
		}
		ups = append(ups, u)
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				if _, err := u.Write([]byte("chunk")); err != nil {
					return
				}
			}
		}()
	}
	shut := make(chan error, 1)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		shut <- s.Shutdown(ctx)
	}()
	wg.Wait() // every writer saw its upload aborted
	if b, err := io.ReadAll(held); err != nil || string(b) != "leased content" {
		t.Fatalf("lease during Shutdown: %q, %v", b, err)
	}
	held.Close()
	within(t, 10*time.Second, "Shutdown after the last lease closed", func() { err = <-shut })
	if err != nil {
		t.Fatalf("Shutdown = %v", err)
	}
	for _, u := range ups {
		if _, err := u.Commit(context.Background()); err == nil {
			t.Error("an upload committed after Shutdown")
		}
	}
	if err := <-runErr; err != nil {
		t.Errorf("Run after Close = %v, want nil", err)
	}
	if err := s.Close(); err != nil {
		t.Errorf("Close after Shutdown = %v", err)
	}
	if err := s.Close(); err != nil {
		t.Errorf("second Close = %v", err)
	}
	if _, err := s.Create(context.Background(), textSpec(t)); !errors.Is(err, ErrClosed) {
		t.Errorf("Create after Close = %v, want ErrClosed", err)
	}

	s2, _ := newTestStore(t, nil)
	r2 := ingest(t, s2, []byte("abandoned"), textSpec(t))
	o, err := s2.Open(context.Background(), r2.Publication.ID)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := s2.Shutdown(ctx); !errors.Is(err, context.Canceled) {
		t.Errorf("Shutdown past its deadline = %v, want context.Canceled", err)
	}
	if _, err := o.Read(make([]byte, 4)); err == nil {
		t.Error("a lease outlived Shutdown's deadline")
	}
	o.Close()
}

// TestObserverNonBlocking (row L4): a blocking observer loses events, which
// are counted, and the engine is unaffected.
func TestObserverNonBlocking(t *testing.T) {
	block := make(chan struct{})
	s, _ := newTestStore(t, func(e *storeEnv) { e.opts.Observer = func(Event) { <-block } })
	defer close(block)
	within(t, 60*time.Second, "100 ingests with a blocked observer", func() {
		for i := 0; i < 100; i++ {
			sp := textSpec(t)
			if _, err := s.Ingest(context.Background(), strings.NewReader(strconv.Itoa(i)), sp); err != nil {
				return
			}
		}
	})
	if u := s.Usage(); u.Publications != 100 {
		t.Fatalf("publications = %d, want 100", u.Publications)
	}
	if n := s.droppedEvents(); n == 0 {
		t.Error("no event was counted as dropped")
	}
}

// TestObserverRedaction (row O1): events and log records carry no digest, URI,
// name, path, grant or content.
func TestObserverRedaction(t *testing.T) {
	var fields []string
	for i := 0; i < reflect.TypeFor[Event]().NumField(); i++ {
		fields = append(fields, reflect.TypeFor[Event]().Field(i).Name)
	}
	if got := strings.Join(fields, ","); got != "Kind,Class,Bytes,Duration,Code" {
		t.Errorf("Event fields = %s, want Kind,Class,Bytes,Duration,Code", got)
	}
	var logs bytes.Buffer
	var mu sync.Mutex
	var events []Event
	s, env := newTestStore(t, func(e *storeEnv) {
		e.opts.Logger = slog.New(slog.NewJSONHandler(&lockedWriter{w: &logs, mu: &mu}, &slog.HandlerOptions{Level: slog.LevelDebug}))
		e.opts.Observer = func(ev Event) { mu.Lock(); events = append(events, ev); mu.Unlock() }
	})
	spec := textSpec(t)
	spec.Name = "canary-name-7f3a.txt"
	r := ingest(t, s, []byte("canary-bytes-91c2"), spec)
	o, err := s.Open(context.Background(), r.Publication.ID)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.ReadAll(o)
	o.Close()
	if err := s.Revoke(context.Background(), r.Publication.ID); err != nil {
		t.Fatal(err)
	}
	env.clock.advance(2 * time.Hour)
	s.sweep(256)
	s.Close()
	mu.Lock()
	out := logs.String()
	mu.Unlock()
	if out == "" {
		t.Fatal("no log record was captured")
	}
	digestHex := strings.TrimPrefix(string(r.Publication.Descriptor.Digest), "sha256:")
	for _, canary := range []string{digestHex, "canary-name-7f3a", string(r.Publication.ID), string(r.UploadID), "canary-bytes-91c2", s.instID, filepath.ToSlash(env.opts.Root), strings.ReplaceAll(env.opts.Root, `\`, `\\`)} {
		if strings.Contains(out, canary) {
			t.Errorf("a log record carries %q", canary)
		}
	}
}

type lockedWriter struct {
	w  io.Writer
	mu *sync.Mutex
}

func (l *lockedWriter) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.w.Write(p)
}
