package hfsctest_test

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/maccavelli/go-mcp-lib/mcp"
	p "github.com/maccavelli/go-mcp-lib/protocol"

	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc"
	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc/broker"
	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc/hfscmcp"
	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc/remote"
	"github.com/maccavelli/mcp-server-magictools/fleet/internal/frame"
	"github.com/maccavelli/mcp-server-magictools/fleet/internal/ipc"
)

// tap is a local endpoint that forwards each connection to a broker and
// keeps the begin results the broker sends, so a test reads the frame plan
// a producer is given without a handshake of its own.
type tap struct {
	mu    sync.Mutex
	plans []beginPlan
	ln    *ipc.Listener
}

type beginPlan struct {
	PartBytes int64  `json:"partBytes"`
	Window    int64  `json:"window"`
	SpoolPath string `json:"spoolPath"`
}

func startTap(t *testing.T, target string) *tap {
	t.Helper()
	dir, err := os.MkdirTemp("", "hfsctap-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	ln, err := ipc.Listen(ipc.HFSC(dir, "hfsctest", strings.Repeat("7a", 16)))
	if err != nil {
		t.Fatal(err)
	}
	tp := &tap{ln: ln}
	var wg sync.WaitGroup
	// The cleanup closes every connection the tap relays before it waits for
	// the relays, so a client the test left open cannot hold it (0044 PLAN, P5
	// pass 6).
	var connsMu sync.Mutex
	var conns []net.Conn
	closed := false
	track := func(cs ...net.Conn) bool {
		connsMu.Lock()
		defer connsMu.Unlock()
		if closed {
			return false
		}
		conns = append(conns, cs...)
		return true
	}
	t.Cleanup(func() {
		_ = ln.Close()
		connsMu.Lock()
		closed = true
		for _, c := range conns {
			_ = c.Close()
		}
		connsMu.Unlock()
		wg.Wait()
	})
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			c, err := ln.Accept()
			if err != nil {
				if errors.Is(err, net.ErrClosed) || errors.Is(err, os.ErrClosed) {
					return
				}
				continue
			}
			ln.Release(c)
			b, err := ipc.Dial(context.Background(), target)
			if err != nil {
				_ = c.Close()
				continue
			}
			if !track(c, b) {
				_ = c.Close()
				_ = b.Close()
				return
			}
			wg.Add(2)
			go func() { defer wg.Done(); _, _ = io.Copy(b, c); _ = b.Close() }()
			go func() { defer wg.Done(); tp.relay(c, b); _ = c.Close() }()
		}
	}()
	return tp
}

// relay copies broker frames to the client, keeping each begin result.
func (tp *tap) relay(client, brokerConn net.Conn) {
	var head [4]byte
	for {
		if _, err := io.ReadFull(brokerConn, head[:]); err != nil {
			return
		}
		body := make([]byte, binary.BigEndian.Uint32(head[:]))
		if _, err := io.ReadFull(brokerConn, body); err != nil {
			return
		}
		var reply struct {
			Result *beginPlan `json:"result"`
		}
		if json.Unmarshal(body, &reply) == nil && reply.Result != nil && reply.Result.PartBytes > 0 {
			tp.mu.Lock()
			tp.plans = append(tp.plans, *reply.Result)
			tp.mu.Unlock()
		}
		if _, err := client.Write(append(head[:], body...)); err != nil {
			return
		}
	}
}

func (tp *tap) last(t *testing.T) beginPlan {
	t.Helper()
	tp.mu.Lock()
	defer tp.mu.Unlock()
	if len(tp.plans) == 0 {
		t.Fatal("no begin result passed the tap")
	}
	return tp.plans[len(tp.plans)-1]
}

func opKey(i int) hfsc.OperationKey {
	return hfsc.OperationKey(fmt.Sprintf("%032x", i+1))
}

// TestDefaultsMatchRecord (row P3): the defaults equal the record's tables
// and values: section 6's class policies and frame plan, section 7's frame
// ceilings, pre-auth slots and handshake timers, and section 10's budgets at
// the default frame. The frame plan is read from the begin results a broker
// sends a producer.
func TestDefaultsMatchRecord(t *testing.T) {
	type pol struct {
		types         string
		maxSize       int64
		ttl, deadline time.Duration
		inlineMax     int64
		inlineEdge    int
	}
	want := map[hfsc.MediaClass]pol{
		hfsc.ClassImage:    {"image/jpeg,image/png,image/gif,image/webp,image/avif,image/heic", 50_000_000, time.Hour, 6 * time.Minute, 1 << 20, 1568},
		hfsc.ClassVideo:    {"video/mp4,video/webm", 2_000_000_000, time.Hour, 30 * time.Minute, 0, 0},
		hfsc.ClassAudio:    {"audio/mpeg,audio/wav,audio/wave,audio/x-wav,audio/ogg,audio/mp4", 200_000_000, time.Hour, 10 * time.Minute, 0, 0},
		hfsc.ClassDocument: {"application/pdf", 100_000_000, time.Hour, 6 * time.Minute, 0, 0},
		hfsc.ClassText:     {"text/plain,text/markdown,text/csv", 100_000_000, time.Hour, 6 * time.Minute, 16 << 10, 0},
		hfsc.ClassJSON:     {"application/json,application/x-ndjson", 100_000_000, time.Hour, 6 * time.Minute, 16 << 10, 0},
		hfsc.ClassBinary:   {"application/octet-stream", 100_000_000, time.Hour, 6 * time.Minute, 0, 0},
	}
	got := hfsc.DefaultPolicies()
	if len(got) != len(want) {
		t.Errorf("FAIL %d default policies, want %d", len(got), len(want))
	}
	for _, g := range got {
		w, ok := want[g.Class]
		types := strings.Join(g.AllowTypes, ",")
		if !ok || types != w.types || g.MaxSize != w.maxSize || g.TTL != w.ttl || g.Deadline != w.deadline ||
			g.InlineMax != w.inlineMax || g.InlineMaxEdge != w.inlineEdge {
			t.Errorf("FAIL policy %s: %s %d %v %v %d %d, want %+v", g.Class, types, g.MaxSize, g.TTL, g.Deadline, g.InlineMax, g.InlineMaxEdge, w)
		}
	}

	if c := frame.HFSCCeilings(); c.PreAuth != 4<<10 || c.Authed != 2<<20 {
		t.Errorf("FAIL frame ceilings %+v, want 4 KiB and 2 MiB", c)
	}
	if ipc.HFSCSlots != 8 || ipc.HFSCFirstFrame != 2*time.Second || ipc.HFSCHandshake != 10*time.Second {
		t.Errorf("FAIL pre-auth slots %d, first frame %v, handshake %v; want 8, 2 s, 10 s", ipc.HFSCSlots, ipc.HFSCFirstFrame, ipc.HFSCHandshake)
	}
	if c := ipc.HFSC(t.TempDir(), "hfsctest", strings.Repeat("7b", 16)); c.Admission.Slots != 8 || c.Admission.Queue != 0 ||
		c.FirstFrame != 2*time.Second || c.Handshake != 10*time.Second {
		t.Errorf("FAIL HFSC listener settings %+v", c)
	}

	// Section 6's frame plan, as begin results through a tap.
	store := mediaStoreNoValidator(t)
	srv, endpoint := startBroker(t, store)
	tp := startTap(t, endpoint)
	g, err := srv.Mint(broker.GrantSpec{Audience: "host", Classes: []hfsc.MediaClass{hfsc.ClassImage, hfsc.ClassVideo,
		hfsc.ClassText, hfsc.ClassBinary, hfsc.ClassAudio}, CallTimeout: time.Hour})
	if err != nil {
		t.Fatal(err)
	}
	c, err := remote.Dial(deadline(t), tp.ln.Addr(), remote.Grant{ID: g.ID, Secret: g.Secret, ExpiresAt: g.ExpiresAt})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = c.Close() }()
	plans := []struct {
		name      string
		mediaType string
		size      int64
		part      int64
		window    int64
		spool     bool
	}{
		{"row 1: video, spool offered", "video/mp4", 300_000, 1 << 20, 1, true},
		{"row 2: 1,000 bytes", "text/plain", 1000, 1000, 1, false},
		{"row 2: 256 KiB", "text/plain", 256 << 10, 256 << 10, 1, false},
		{"row 3: over 16 MiB", "text/plain", 16<<20 + 1, 1 << 20, 4, false},
		{"row 3: binary", "application/octet-stream", 2 << 20, 1 << 20, 4, false},
		{"row 3: audio", "audio/mpeg", 2 << 20, 1 << 20, 4, false},
		{"row 4: a 2 MiB image", "image/png", 2 << 20, 256 << 10, 2, false},
	}
	for i, pl := range plans {
		u, err := c.Create(deadline(t), hfsc.IngestSpec{Name: "o", MediaType: pl.mediaType, Size: pl.size, OperationKey: opKey(i)})
		if err != nil {
			t.Fatalf("FAIL %s: begin: %v", pl.name, err)
		}
		b := tp.last(t)
		if b.PartBytes != pl.part || b.Window != pl.window || (b.SpoolPath != "") != pl.spool {
			t.Errorf("FAIL %s: part %d window %d spool %v, want %d %d %v", pl.name, b.PartBytes, b.Window, b.SpoolPath != "",
				pl.part, pl.window, pl.spool)
		}
		_ = u.Abort(deadline(t))
	}

	// Section 10's budgets at the default frame, as a link carries them.
	own := mediaStoreNoValidator(t)
	server := newServer(t)
	if err := hfscmcp.RegisterTools(server, own, hfscmcp.Options{Authority: "ddg", Store: own}); err != nil {
		t.Fatal(err)
	}
	if err := mcp.AddTool(server, &mcp.ToolRegistration{Name: "deliver"},
		func(ctx context.Context, req *mcp.ToolRequest, _ map[string]any) (*p.CallToolResult, any, error) {
			res, err := hfscmcp.Deliver(ctx, req, bytes.NewReader([]byte("budget")),
				hfsc.IngestSpec{Name: "b.txt", MediaType: "text/plain", OperationKey: opKey(20)}, hfscmcp.DeliveryPolicy{Mode: hfscmcp.ModeLink})
			return res, nil, err
		}); err != nil {
		t.Fatal(err)
	}
	res, err := connect(t, server).CallTool(deadline(t), "deliver", nil)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := json.Marshal(res)
	if !bytes.Contains(body, []byte(`"readMax":3096576`)) || !bytes.Contains(body, []byte(`"partSize":2097152`)) {
		t.Errorf("FAIL the default frame's link budgets: %s", body)
	}
}

// mediaStoreNoValidator is a store that checks declared types only, so the
// plan's begin needs no real media.
func mediaStoreNoValidator(t *testing.T) *hfsc.Store {
	t.Helper()
	s, err := hfsc.New(context.Background(), hfsc.Options{Root: t.TempDir() + string(os.PathSeparator) + "root",
		Namespace: "hfsctest", Quota: noFloor()})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}
