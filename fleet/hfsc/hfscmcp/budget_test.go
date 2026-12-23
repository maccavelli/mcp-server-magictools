package hfscmcp

import (
	"bytes"
	"encoding/json"
	"errors"
	"go/parser"
	"go/token"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/maccavelli/go-mcp-lib/mcp"
	p "github.com/maccavelli/go-mcp-lib/protocol"
	"github.com/maccavelli/go-mcp-lib/transport"
)

const sixteenMiB = 16 << 20

// readOver reads uri through a client session and returns its one item. Every
// caller moves more than 4 MiB, so the read runs under the test's own context,
// bounded only by go test -timeout: under -race a 12.5 MB read can outlast a
// fixed hang bound, which must not decide the result (owner ruling,
// 2026-12-23).
func readOver(t *testing.T, what string, cs *mcp.ClientSession, uri string) contentItem {
	t.Helper()
	res, err := cs.ReadResource(t.Context(), uri)
	mustf(t, err, "%s: read", what)
	body, err := json.Marshal(res)
	mustf(t, err, "%s: encode", what)
	var rr readResult
	mustf(t, json.Unmarshal(body, &rr), "%s: decode", what)
	if len(rr.Contents) != 1 {
		t.Fatalf("FAIL %s: %d contents", what, len(rr.Contents))
	}
	return rr.Contents[0]
}

func large(frame int) transport.Limits {
	event := frame
	return transport.Limits{FrameBytes: &frame, EventBytes: &event, AllowLargeEvents: event > 8<<20}
}

// TestBudgetsFollowFrameBytes (row G4): with FrameBytes 16 MiB, readMax is
// 12,533,760 and partSize 8,388,608; an object of readMax bytes reads as one
// blob over transport.IO pipes with 16 MiB on both peers and over the HTTP
// pair with FrameBytes and EventBytes 16 MiB on both peers, and one 8 MiB part
// reads exactly over the pipes. The part is smaller than the object, so its
// read over HTTP proves nothing the object's does not (owner ruling,
// 2026-12-23, "Trim G7 and G4 (Recommended)").
func TestBudgetsFollowFrameBytes(t *testing.T) {
	if got, want := readMaxOf(sixteenMiB), int64(12_533_760); got != want {
		t.Errorf("FAIL readMax(16 MiB) = %d, want %d", got, want)
	}
	if got, want := partSizeOf(sixteenMiB), int64(8_388_608); got != want {
		t.Errorf("FAIL partSize(16 MiB) = %d, want %d", got, want)
	}
	store := newStore(t, storeOpts{frame: sixteenMiB})
	server := newServer(t, nil)
	mustf(t, RegisterTools(server, store, Options{Authority: testAuthority, Store: store, FrameBytes: sixteenMiB, Audience: "aud-a"}), "RegisterTools")
	whole := randomBytes(12_533_760)
	r1 := put(t, store, whole, spec("w", "application/octet-stream", "aud-a"))
	parted := randomBytes(8_388_608 + 1)
	r2 := put(t, store, parted, spec("p", "application/octet-stream", "aud-a"))
	limits := large(sixteenMiB)
	pipe := connect(t, server, &limits, &limits, nil)
	handler, err := server.HTTPHandler(&mcp.HTTPServerOptions{JSONResponse: true, Limits: limits})
	mustf(t, err, "HTTPHandler")
	listener := httptest.NewServer(handler)
	t.Cleanup(listener.Close)
	hc, err := transport.HTTPClient(listener.URL, &transport.HTTPClientOptions{Limits: limits})
	mustf(t, err, "HTTPClient")
	client, err := mcp.NewClient(&mcp.ClientOptions{Implementation: &p.Implementation{Name: "http", Version: "1"}})
	mustf(t, err, "NewClient")
	httpSession, err := client.Connect(deadline(t), hc)
	mustf(t, err, "HTTP connect")
	t.Cleanup(func() { _ = httpSession.Close() })
	for name, cs := range map[string]*mcp.ClientSession{"transport.IO": pipe, "HTTP": httpSession} {
		item := readOver(t, name+" object of readMax bytes", cs, objURI(testAuthority, r1.Publication.ID))
		if !bytes.Equal(blobOf(t, name+" whole", item), whole) {
			t.Errorf("FAIL %s: the readMax-byte object differs", name)
		}
	}
	part := readOver(t, "transport.IO part 0", pipe, objURI(testAuthority, r2.Publication.ID)+"/parts/0")
	if !bytes.Equal(blobOf(t, "transport.IO part", part), parted[:8_388_608]) {
		t.Error("FAIL transport.IO: the 8 MiB part differs")
	}
}

// TestReaderFrameNotBelowSender (row G7): (1) the budgets come from the
// FrameBytes option alone, 0 giving the 4 MiB defaults, shown through reads at
// FrameBytes 0 and 1 MiB (the 16 MiB budgets are G4's; owner ruling,
// 2026-12-23, "Trim G7 and G4 (Recommended)"); (2) over transport.IO pipes, a
// 5 MiB read from a 16 MiB sender ends a default-frame reader's session with
// ErrResourceLimit, and with both peers at 16 MiB it is delivered.
func TestReaderFrameNotBelowSender(t *testing.T) {
	if readMaxOf(0) != 3_096_576 || partSizeOf(0) != 2_097_152 {
		t.Errorf("FAIL FrameBytes 0: readMax %d partSize %d, want 3,096,576 and 2,097,152", readMaxOf(0), partSizeOf(0))
	}
	for _, frame := range []int64{0, oneMiB} {
		f := frame
		if f == 0 {
			f = 4 << 20
		}
		s := serve(t, frame, storeOpts{}, Options{})
		_, within := s.put(t, randomBytes(int(wantReadMax(f))), "application/octet-stream")
		_, over := s.put(t, randomBytes(int(wantReadMax(f))+1), "application/octet-stream")
		if rr := decodeRead(t, "within", s.raw.read(t, within)); rr.Contents[0].Blob == nil {
			t.Errorf("FAIL FrameBytes %d: an object of readMax bytes is not one blob", frame)
		}
		if rr := decodeRead(t, "over", s.raw.read(t, over)); rr.Contents[0].MIMEType != ManifestType {
			t.Errorf("FAIL FrameBytes %d: an object over readMax is not the manifest", frame)
		}
	}
	store := newStore(t, storeOpts{frame: sixteenMiB})
	server := newServer(t, nil)
	mustf(t, RegisterTools(server, store, Options{Authority: testAuthority, Store: store, FrameBytes: sixteenMiB, Audience: "aud-a"}), "RegisterTools")
	data := randomBytes(5 << 20)
	uri := objURI(testAuthority, put(t, store, data, spec("five", "application/octet-stream", "aud-a")).Publication.ID)
	sender := frameLimits(sixteenMiB)
	small := connect(t, server, sender, nil, nil)
	// A 5 MiB transfer: bounded by go test -timeout alone, as in readOver.
	if _, err := small.ReadResource(t.Context(), uri); err == nil {
		t.Error("FAIL a 5 MiB read reached a default-frame reader")
	}
	if err := small.Wait(deadline(t)); err == nil || !errors.Is(err, mcp.ErrResourceLimit) {
		t.Errorf("FAIL the default-frame reader's session ended with %v, want ErrResourceLimit", err)
	}
	both := connect(t, server, sender, frameLimits(sixteenMiB), nil)
	if !bytes.Equal(blobOf(t, "both 16 MiB", readOver(t, "both 16 MiB", both, uri)), data) {
		t.Error("FAIL with both peers at 16 MiB the read differs")
	}
}

// survivalClaim is a sentence that promises an object survives a restart
// (row S17), with up to three words between.
var survivalClaim = regexp.MustCompile(`(?i)surviv\w*\W+(?:\w+\W+){0,3}restart`)

// TestDurabilityDocumentedMeaning (row S17): no doc comment or string of the
// HFSC packages (tool descriptions included) promises that an object survives
// a restart; process means the cache root, for as long as the process runs.
func TestDurabilityDocumentedMeaning(t *testing.T) {
	root := ".."
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && d.Name() == "testdata" {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if _, err := parser.ParseFile(token.NewFileSet(), path, src, parser.ParseComments); err != nil {
			return err
		}
		text := strings.Join(strings.Fields(string(src)), " ")
		text = strings.ReplaceAll(text, " // ", " ")
		if m := survivalClaim.FindString(text); m != "" {
			t.Errorf("FAIL %s promises survival of a restart: %q", path, m)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
