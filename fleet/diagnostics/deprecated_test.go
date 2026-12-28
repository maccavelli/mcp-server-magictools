package diagnostics_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"strings"
	"testing"

	"github.com/maccavelli/mcp-server-magictools/fleet/diagnostics"
)

// TestDiagnosticsRegisterToolDeprecated is 0046-MADR row O5: RegisterTool is
// marked deprecated in favour of cssamcp.RegisterInternalLogsTool, and still
// serves its *Buffer until the last cutover deletes it.
func TestDiagnosticsRegisterToolDeprecated(t *testing.T) {
	f, err := parser.ParseFile(token.NewFileSet(), "tool.go", nil, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	var doc string
	for _, d := range f.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Name.Name == "RegisterTool" {
			doc = fn.Doc.Text()
		}
	}
	if doc == "" {
		t.Fatal("FAIL RegisterTool not found with a doc comment in tool.go")
	}
	deprecated := false
	for _, para := range strings.Split(doc, "\n\n") {
		if strings.HasPrefix(para, "Deprecated: ") && strings.Contains(para, "cssamcp.RegisterInternalLogsTool") {
			deprecated = true
		}
	}
	if !deprecated {
		t.Errorf("FAIL RegisterTool's doc has no paragraph starting \"Deprecated: \" naming cssamcp.RegisterInternalLogsTool:\n%s", doc)
	}

	// It still works on its *Buffer.
	buffer, err := diagnostics.NewBuffer(diagnostics.BufferOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := buffer.Write([]byte("deprecated but served\n")); err != nil {
		t.Fatal(err)
	}
	server := newServer(t)
	if err := diagnostics.RegisterTool(server, buffer, "deprecated check", nil); err != nil {
		t.Fatal(err)
	}
	if got := call(t, connect(t, server), map[string]any{}); !strings.Contains(got, "deprecated but served") {
		t.Errorf("FAIL the deprecated tool no longer serves its buffer: %q", got)
	}
}
