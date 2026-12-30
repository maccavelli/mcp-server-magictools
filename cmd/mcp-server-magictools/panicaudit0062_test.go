package main

// 0062 row RC6: panicAudit keeps its stderr and structured-log steps; its Recall step is gone.

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestPanicAuditWritesStderrAndLog: stderr holds "PANIC [name]" and the stack; the log holds the func and panic
// attributes.
func TestPanicAuditWritesStderrAndLog(t *testing.T) {
	errFile, err := os.Create(filepath.Join(t.TempDir(), "stderr"))
	if err != nil {
		t.Fatal(err)
	}
	savedErr := os.Stderr
	os.Stderr = errFile
	t.Cleanup(func() { os.Stderr = savedErr })
	var logBuf bytes.Buffer
	savedLog := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&logBuf, nil)))
	t.Cleanup(func() { slog.SetDefault(savedLog) })

	panicAudit("auditTarget0062", "boom-0062")

	os.Stderr = savedErr
	if err := errFile.Close(); err != nil {
		t.Fatal(err)
	}
	stderr, err := os.ReadFile(errFile.Name())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(stderr), "PANIC [auditTarget0062]: boom-0062\n") ||
		!strings.Contains(string(stderr), "TestPanicAuditWritesStderrAndLog") {
		t.Errorf("FAIL [RC6] stderr does not hold the PANIC line and the stack:\n%s", stderr)
	}
	var rec map[string]any
	if err := json.Unmarshal(bytes.TrimSpace(logBuf.Bytes()), &rec); err != nil {
		t.Fatalf("FAIL [RC6] want one JSON log record, got %q: %v", logBuf.String(), err)
	}
	if rec["func"] != "auditTarget0062" || rec["panic"] != "boom-0062" || rec["level"] != "ERROR" {
		t.Errorf("FAIL [RC6] log record %v, want level ERROR with func and panic attributes", rec)
	}
}
