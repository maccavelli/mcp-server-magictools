package handshake

import (
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
	"time"
)

func v1Hello() Hello {
	return Hello{
		Protocols:   []string{"hfsc/1"},
		Profiles:    []string{"jsonrpc", "spool"},
		Encodings:   []string{"identity"},
		GrantID:     "00112233445566778899aabbccddeeff",
		ClientNonce: strings.Repeat("aa", 32),
	}
}

func v1Result() Result {
	return Result{
		Protocol:    "hfsc/1",
		Profiles:    []string{"jsonrpc", "spool"},
		Encodings:   []string{"identity"},
		ServerNonce: strings.Repeat("bb", 32),
	}
}

func v1Key() []byte {
	k := make([]byte, 32)
	for i := range k {
		k[i] = byte(i)
	}
	return k
}

func TestHandshakeVectors(t *testing.T) {
	labels := HFSCLabels()
	tr, err := Transcript(labels, v1Hello(), v1Result(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(tr) != 297 {
		t.Fatalf("len(T) = %d, want 297", len(tr))
	}
	th := hex.EncodeToString(TH(tr))
	if th != "f09c4d67b0d38355907092c16ed793ec6b4b77527fce3fe55e7ae2df349dd7dc" {
		t.Fatalf("TH = %s", th)
	}
	server, err := MAC(v1Key(), labels.ServerProof, tr)
	if err != nil {
		t.Fatal(err)
	}
	client, err := MAC(v1Key(), labels.ClientProof, tr)
	if err != nil {
		t.Fatal(err)
	}
	if hex.EncodeToString(server) != "9cc6446b450c561afa0e31c6a3475b33130c68a4ae495604b752cbdef38bf3d9" {
		t.Fatalf("serverProof = %x", server)
	}
	if hex.EncodeToString(client) != "79a9a836d3b6aaba43403eb577fd6e1237d1f0da638ab61e6b4e9117dc7f7ef9" {
		t.Fatalf("clientProof = %x", client)
	}
	secret := base64.RawURLEncoding.EncodeToString(v1Key())
	if secret != "AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8" {
		t.Fatalf("secret = %s", secret)
	}
	k2 := make([]byte, 32)
	for i := range k2 {
		k2[i] = byte(0x20 + i)
	}
	attach, err := AttachProof(k2, labels.AttachProof, "0123456789abcdef0123456789abcdef", "ffeeddccbbaa99887766554433221100", TH(tr))
	if err != nil {
		t.Fatal(err)
	}
	if hex.EncodeToString(attach) != "e23f737d8cd42c57b82bc511a9d96daa629dc3a6d04ab71f0cf639d3c9dc6c4e" {
		t.Fatalf("attachProof = %x", attach)
	}
}

func TestTranscriptInjective(t *testing.T) {
	labels := HFSCLabels()
	left := v1Hello()
	left.Profiles = []string{"ab", "c"}
	right := v1Hello()
	right.Profiles = []string{"a", "bc"}
	a, err := Transcript(labels, left, v1Result(), nil)
	if err != nil {
		t.Fatal(err)
	}
	b, err := Transcript(labels, right, v1Result(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(a, b) {
		t.Fatal("list encoding collided: [ab,c] and [a,bc]")
	}
	none := v1Result()
	none.Encodings = []string{}
	some := v1Result()
	some.Encodings = []string{"identity"}
	ea, err := Transcript(labels, v1Hello(), none, nil)
	if err != nil {
		t.Fatal(err)
	}
	eb, err := Transcript(labels, v1Hello(), some, nil)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(ea, eb) {
		t.Fatal("an empty list collided with a one-element list")
	}
	one := v1Result()
	one.Profiles = []string{"jsonrpc"}
	two := v1Result()
	two.Profiles = []string{"spool", "jsonrpc"}
	ta, err := Transcript(labels, v1Hello(), one, nil)
	if err != nil {
		t.Fatal(err)
	}
	tb, err := Transcript(labels, v1Hello(), two, nil)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(ta, tb) {
		t.Fatal("selected profiles left out of T")
	}
	swapped := v1Hello()
	swapped.Protocols = []string{"hfsc/1", "other"}
	reordered := v1Hello()
	reordered.Protocols = []string{"other", "hfsc/1"}
	// "other" is 5 bytes, within the 32-byte element bound, but the hello
	// validator is not this function. Encoding must keep order.
	oa, err := Transcript(labels, swapped, v1Result(), nil)
	if err != nil {
		t.Fatal(err)
	}
	ob, err := Transcript(labels, reordered, v1Result(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(oa, ob) {
		t.Fatal("list order was not preserved")
	}
}

func TestProofLabelsDistinct(t *testing.T) {
	labels := HFSCLabels()
	if labels.ServerProof == labels.ClientProof {
		t.Fatal("client and server labels are equal")
	}
	tr, err := Transcript(labels, v1Hello(), v1Result(), nil)
	if err != nil {
		t.Fatal(err)
	}
	server, err := MAC(v1Key(), labels.ServerProof, tr)
	if err != nil {
		t.Fatal(err)
	}
	client, err := MAC(v1Key(), labels.ClientProof, tr)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(server, client) {
		t.Fatal("client and server proofs collided")
	}
}

func TestReplayAcrossSessions(t *testing.T) {
	labels := HFSCLabels()
	other := v1Result()
	other.ServerNonce = strings.Repeat("cc", 32)
	a, err := Transcript(labels, v1Hello(), v1Result(), nil)
	if err != nil {
		t.Fatal(err)
	}
	b, err := Transcript(labels, v1Hello(), other, nil)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(a, b) {
		t.Fatal("serverNonce left out of T")
	}
	proof, err := MAC(v1Key(), labels.ServerProof, a)
	if err != nil {
		t.Fatal(err)
	}
	want, err := MAC(v1Key(), labels.ServerProof, b)
	if err != nil {
		t.Fatal(err)
	}
	if Verify(hex.EncodeToString(proof), want) {
		t.Fatal("a proof from another serverNonce verified")
	}
}

func TestClientVerifiesServerFirst(t *testing.T) {
	var sent int
	c := &Client{Protocol: HFSCProtocol(), Key: v1Key(), Hello: v1Hello()}
	err := c.OnResult(v1Result(), strings.Repeat("00", 32), func([]byte) error {
		sent++
		return nil
	})
	if err == nil {
		t.Fatal("forged proof was accepted")
	}
	if sent != 0 {
		t.Fatal("client sent auth before verifying serverProof")
	}
}

func TestProofCompareConstantTime(t *testing.T) {
	tr, err := Transcript(HFSCLabels(), v1Hello(), v1Result(), nil)
	if err != nil {
		t.Fatal(err)
	}
	want, err := MAC(v1Key(), HFSCLabels().ServerProof, tr)
	if err != nil {
		t.Fatal(err)
	}
	if !Verify(hex.EncodeToString(want), want) {
		t.Fatal("a matching proof did not verify")
	}
	flipped := hex.EncodeToString(want)
	flipped = "0" + flipped[1:]
	if Verify(flipped, want) && hex.EncodeToString(want)[0] != '0' {
		t.Fatal("a changed proof verified")
	}
	// The source scan parses the package's non-test files, so a comment never
	// satisfies or trips it (A17).
	fset := token.NewFileSet()
	files := parseSources(t, fset, filepath.Dir(callerFile(t)))
	for _, finding := range proofCompareFindings(fset, files) {
		t.Error(finding)
	}
}

// forbiddenCompare names calls that compare bytes or strings in variable time.
var forbiddenCompare = map[string]bool{
	"bytes.Equal": true, "bytes.Compare": true, "strings.EqualFold": true, "strings.Compare": true,
	"slices.Equal": true, "slices.Compare": true, "reflect.DeepEqual": true,
}

// proofOperand matches an operand that names a proof, its hex form or a MAC.
var proofOperand = regexp.MustCompile(`(?i)proof|hex|\bmac\b`)

func parseSources(t *testing.T, fset *token.FileSet, dir string) map[string]*ast.File {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]*ast.File{}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, filepath.Join(dir, e.Name()), nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		files[e.Name()] = f
	}
	return files
}

// proofCompareFindings checks A17 over parsed sources: Verify returns the
// result of an hmac.Equal call and compares nothing with == or != except
// against nil; no file calls a variable-time comparison; and no == or !=
// anywhere has an operand that names a proof, its hex or a MAC.
func proofCompareFindings(fset *token.FileSet, files map[string]*ast.File) []string {
	var findings []string
	var verify *ast.FuncDecl
	for name, f := range files {
		src, err := os.ReadFile(fset.File(f.Pos()).Name())
		if err != nil {
			return append(findings, fmt.Sprintf("%s: %v", name, err))
		}
		text := func(n ast.Node) string {
			return string(src[fset.Position(n.Pos()).Offset:fset.Position(n.End()).Offset])
		}
		for _, d := range f.Decls {
			if fn, ok := d.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Name.Name == "Verify" {
				verify = fn
			}
		}
		ast.Inspect(f, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.CallExpr:
				if sel := selectorName(x.Fun); forbiddenCompare[sel] {
					findings = append(findings, fmt.Sprintf("%s: %s calls %s", name, fset.Position(x.Pos()), sel))
				}
			case *ast.BinaryExpr:
				// A length or nil check compares no content, so those are skipped.
				skip := isLen(x.X) || isLen(x.Y) || isNil(x.X) || isNil(x.Y)
				if (x.Op == token.EQL || x.Op == token.NEQ) && !skip && (proofOperand.MatchString(text(x.X)) || proofOperand.MatchString(text(x.Y))) {
					findings = append(findings, fmt.Sprintf("%s: %s compares a proof with %s: %s", name, fset.Position(x.Pos()), x.Op, text(x)))
				}
			}
			return true
		})
	}
	if verify == nil {
		return append(findings, "no func Verify in the package")
	}
	var returnsHMAC bool
	ast.Inspect(verify.Body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.ReturnStmt:
			if len(x.Results) == 1 {
				if call, ok := x.Results[0].(*ast.CallExpr); ok && selectorName(call.Fun) == "hmac.Equal" {
					returnsHMAC = true
				}
			}
		case *ast.BinaryExpr:
			if (x.Op == token.EQL || x.Op == token.NEQ) && !isNil(x.X) && !isNil(x.Y) {
				findings = append(findings, fmt.Sprintf("Verify: %s compares with %s", fset.Position(x.Pos()), x.Op))
			}
		}
		return true
	})
	if !returnsHMAC {
		findings = append(findings, "Verify does not return the result of an hmac.Equal call")
	}
	return findings
}

func selectorName(e ast.Expr) string {
	sel, ok := e.(*ast.SelectorExpr)
	if !ok {
		return ""
	}
	pkg, ok := sel.X.(*ast.Ident)
	if !ok {
		return ""
	}
	return pkg.Name + "." + sel.Sel.Name
}

func isLen(e ast.Expr) bool {
	call, ok := e.(*ast.CallExpr)
	if !ok {
		return false
	}
	id, ok := call.Fun.(*ast.Ident)
	return ok && id.Name == "len"
}

func isNil(e ast.Expr) bool {
	id, ok := e.(*ast.Ident)
	return ok && id.Name == "nil"
}

func TestSecretFormat(t *testing.T) {
	good := "AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8"
	if _, err := DecodeSecret(good); err != nil {
		t.Fatal(err)
	}
	bad := []string{
		good[:42],
		good + "A",
		good + "=",
		good[:41] + "+A",
		trailingBits(t),
	}
	for _, s := range bad {
		if _, err := DecodeSecret(s); err == nil {
			t.Fatalf("accepted %q", s)
		}
	}
}

func trailingBits(t *testing.T) string {
	t.Helper()
	enc := base64.RawURLEncoding.EncodeToString(bytes.Repeat([]byte{0x11}, 32))
	alphabet := "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_"
	last := enc[len(enc)-1]
	for i := 0; i < len(alphabet); i++ {
		c := alphabet[i]
		if c == last {
			continue
		}
		trial := enc[:len(enc)-1] + string(c)
		if _, err := base64.RawURLEncoding.Strict().DecodeString(trial); err == nil {
			continue
		}
		if _, err := base64.RawURLEncoding.DecodeString(trial); err == nil {
			return trial
		}
	}
	t.Fatal("no trailing-bits secret")
	return ""
}

func TestPreAuthStateMachine(t *testing.T) {
	proto := HFSCProtocol()
	now := time.Date(2026, 12, 17, 0, 0, 0, 0, time.UTC)
	lookup := func(id string) (Grant, bool) {
		if id != v1Hello().GrantID {
			return Grant{}, false
		}
		return Grant{ID: id, Secret: "AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8", Expires: now.Add(time.Hour)}, true
	}
	fresh := func() *Machine {
		m := NewMachine(proto, lookup, func() time.Time { return now })
		m.Accept(now)
		return m
	}
	valid := helloBody(t, v1Hello())
	m := fresh()
	if _, closeConn, err := m.Frame(now.Add(3*time.Second), valid); !closeConn || !errors.Is(err, errTimer) {
		t.Fatalf("first-frame timer did not close: close=%v err=%v", closeConn, err)
	}
	m = fresh()
	reply, closeConn, err := m.Frame(now, valid)
	if err != nil || closeConn || len(reply) == 0 {
		t.Fatalf("hello = %v close=%v reply=%d", err, closeConn, len(reply))
	}
	if _, closeConn, _ := m.Frame(now.Add(time.Second), valid); !closeConn {
		t.Fatal("a second hello was accepted")
	}

	// Each deviation carries a hello that is valid in every other respect, so
	// only its own check can close it, and the cause names that check.
	params := string(helloParams(t, v1Hello()))
	pad := proto.PreAuth + 1 - len(valid)
	for _, tc := range []struct {
		name  string
		body  []byte
		cause error
	}{
		{"a notification", []byte(`{"jsonrpc":"2.0","method":"hfsc.hello","params":` + params + `}`), errNotification},
		{"another method", []byte(`{"jsonrpc":"2.0","id":1,"method":"hfsc.begin","params":` + params + `}`), errMethod},
		{"a batch of one valid hello", []byte("[" + string(valid) + "]"), errBatch},
		{"a valid hello padded over 4 KiB", []byte("{" + strings.Repeat(" ", pad) + string(valid[1:])), errOversize},
	} {
		reply, closeConn, err := fresh().Frame(now, tc.body)
		if !closeConn || reply != nil || !errors.Is(err, tc.cause) {
			t.Fatalf("%s (%d bytes) was not closed by its own check: close=%v reply=%d err=%v, want %v", tc.name, len(tc.body), closeConn, len(reply), err, tc.cause)
		}
	}

	// W7's 10 s to authenticate: a valid auth one second inside the handshake
	// time authenticates, and the same auth one second past it closes. The
	// times are the test's own; no wall clock decides either outcome.
	m = fresh()
	reply, _, err = m.Frame(now, valid)
	if err != nil {
		t.Fatal(err)
	}
	authed, closeConn, err := m.Frame(now.Add(proto.Handshake-time.Second), authBody(t, proto, reply))
	if err != nil || closeConn || len(authed) == 0 {
		t.Fatalf("a valid auth inside the handshake time: close=%v err=%v reply=%d", closeConn, err, len(authed))
	}
	m = fresh()
	reply, _, err = m.Frame(now, valid)
	if err != nil {
		t.Fatal(err)
	}
	late, closeConn, err := m.Frame(now.Add(proto.Handshake+time.Second), authBody(t, proto, reply))
	if !closeConn || late != nil || !errors.Is(err, errTimer) {
		t.Fatalf("the 10 s handshake timer did not close a valid auth at 11 s: close=%v err=%v reply=%d", closeConn, err, len(late))
	}
}

// TestDummyKeyOracle is review finding C1: the hello reply for an unknown
// grant must not be verifiable by anyone outside the broker. Its key is the
// broker's dummy key, 32 bytes from crypto/rand drawn once per broker, never
// a public constant, and never printed.
func TestDummyKeyOracle(t *testing.T) {
	now := time.Date(2026, 12, 19, 0, 0, 0, 0, time.UTC)
	proto := HFSCProtocol()
	var proofs []string
	for range 2 {
		m := NewMachine(proto, nil, func() time.Time { return now })
		m.Accept(now)
		reply, closeConn, err := m.Frame(now, helloBody(t, v1Hello()))
		if err != nil || closeConn {
			t.Fatalf("hello for an unknown grant: close=%v err=%v", closeConn, err)
		}
		result, proof := helloReply(t, reply)
		tr, err := Transcript(HFSCLabels(), v1Hello(), result, nil)
		if err != nil {
			t.Fatal(err)
		}
		public, err := MAC(bytes.Repeat([]byte{0xff}, proofBytes), HFSCLabels().ServerProof, tr)
		if err != nil {
			t.Fatal(err)
		}
		if Verify(proof, public) {
			t.Fatal("ORACLE: an outside client verified serverProof with the public key 0xff x 32, so the grant is known unusable")
		}
		zero, err := MAC(make([]byte, proofBytes), HFSCLabels().ServerProof, tr)
		if err != nil {
			t.Fatal(err)
		}
		if Verify(proof, zero) {
			t.Fatal("ORACLE: serverProof verified under the all-zero key")
		}
		own, err := proto.dummyMAC(HFSCLabels().ServerProof, tr)
		if err != nil {
			t.Fatal(err)
		}
		if !Verify(proof, own) {
			t.Fatal("the unknown grant's serverProof is not keyed with this broker's dummy key")
		}
		mine, err := proto.dummyMAC(HFSCLabels().ServerProof, tr)
		if err != nil {
			t.Fatal(err)
		}
		theirs, err := HFSCProtocol().dummyMAC(HFSCLabels().ServerProof, tr)
		if err != nil {
			t.Fatal(err)
		}
		if bytes.Equal(mine, theirs) {
			t.Fatal("two brokers hold the same dummy key")
		}
		proofs = append(proofs, proof)
	}
	if proofs[0] == proofs[1] {
		t.Fatal("two hellos produced the same serverProof; the server nonce did not change")
	}
	keyBytes := regexp.MustCompile(`[0-9a-fA-F]{64}|\[(\d+[ ,]+){31}\d+\]|(0x[0-9a-f]{1,2}, ){31}0x[0-9a-f]{1,2}`)
	for _, format := range []string{"%v", "%+v", "%#v", "%s", "%x", "%q"} {
		if out := fmt.Sprintf(format, proto); keyBytes.MatchString(out) {
			t.Fatalf("fmt %s of the Protocol prints 32 bytes: %s", format, out)
		}
	}
	bare := proto
	bare.dummyMAC = nil
	m := NewMachine(bare, nil, func() time.Time { return now })
	m.Accept(now)
	if reply, closeConn, _ := m.Frame(now, helloBody(t, v1Hello())); !closeConn || reply != nil {
		t.Fatal("a Protocol without a dummy key answered a hello")
	}
}

// helloReply decodes a hello reply into the Result and the serverProof hex.
func helloReply(t *testing.T, reply []byte) (Result, string) {
	t.Helper()
	var env struct {
		Result struct {
			Result
			ServerProof string `json:"serverProof"`
		} `json:"result"`
	}
	if err := jsonv2.Unmarshal(reply, &env); err != nil {
		t.Fatal(err)
	}
	return env.Result.Result, env.Result.ServerProof
}

// authBody builds the client's valid auth frame for a hello reply, keyed with
// the V1 key the test grant holds.
func authBody(t *testing.T, proto Protocol, reply []byte) []byte {
	t.Helper()
	result, _ := helloReply(t, reply)
	tr, err := Transcript(proto.Labels, v1Hello(), result, proto.Extend)
	if err != nil {
		t.Fatal(err)
	}
	mac, err := MAC(v1Key(), proto.Labels.ClientProof, tr)
	if err != nil {
		t.Fatal(err)
	}
	return []byte(`{"jsonrpc":"2.0","id":2,"method":"` + proto.AuthMethod + `","params":{"clientProof":"` + hex.EncodeToString(mac) + `"}}`)
}

func helloParams(t *testing.T, h Hello) []byte {
	t.Helper()
	params, err := jsonv2.Marshal(h)
	if err != nil {
		t.Fatal(err)
	}
	return params
}

func helloBody(t *testing.T, h Hello) []byte {
	t.Helper()
	params, err := jsonv2.Marshal(h)
	if err != nil {
		t.Fatal(err)
	}
	body, err := jsonv2.Marshal(struct {
		JSONRPC string         `json:"jsonrpc"`
		ID      int            `json:"id"`
		Method  string         `json:"method"`
		Params  jsontext.Value `json:"params"`
	}{JSONRPC: "2.0", ID: 1, Method: "hfsc.hello", Params: jsontext.Value(params)})
	if err != nil {
		t.Fatal(err)
	}
	return body
}

func callerFile(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("no caller")
	}
	return file
}
