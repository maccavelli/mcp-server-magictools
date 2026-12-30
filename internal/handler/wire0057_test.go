package handler

import (
	"context"
	"encoding/json"
	"io"
	"strings"
	"testing"

	"github.com/maccavelli/mcp-server-magictools/internal/logging"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const exhausted = "all argument repair strategies exhausted"

// hasRecord reports whether one record of log holds every part.
func hasRecord(log string, parts ...string) bool {
lines:
	for _, line := range strings.Split(log, "\n") {
		for _, part := range parts {
			if !strings.Contains(line, part) {
				continue lines
			}
		}
		return true
	}
	return false
}

// wireSecretsAbsent fails for every record or response that holds a prompt it must not.
func wireSecretsAbsent(t *testing.T, log, answered string) {
	t.Helper()
	for _, secret := range []string{"zzwireinvalid", "zzwirenamespaced"} {
		for _, line := range strings.Split(log, "\n") {
			if strings.Contains(line, secret) {
				row := "W19"
				if strings.Contains(line, "[WIRE-OUT]") {
					row = "W20"
				}
				t.Errorf("FAIL [%s] the log holds the prompt %q: %.600s", row, secret, line)
			}
		}
	}
	for _, secret := range []string{"zzwireargs", "zzwiremeta", "zzwireobject", "zzwireproxy", "zzwirestring"} {
		for _, line := range strings.Split(log, "\n") {
			if strings.Contains(line, secret) {
				row := "W16"
				if strings.Contains(line, exhausted) {
					row = "W17"
				}
				t.Errorf("FAIL [%s] the log holds the prompt %q: %.600s", row, secret, line)
				break
			}
		}
		if strings.Contains(answered, secret) {
			t.Errorf("FAIL [W16] a response holds the prompt %q", secret)
		}
	}
}

// TestUserPromptNeverOnTheWire (0057 D7, W16 to W20): a real server over the two stdio wire taps, at TRACE. Neither
// tap, nor anything the server logs while it answers, holds a prompt. The one response that holds it is the
// validation error that returns the caller its own arguments.
func TestUserPromptNeverOnTheWire(t *testing.T) {
	h, _ := newOneVectorHandler(t)
	// The internal tools are in the store with their schemas, as after boot, so call_proxy validates against them.
	var internal []*mcp.Tool
	if err := json.Unmarshal(InternalToolsInventoryJSON, &internal); err != nil {
		t.Fatal(err)
	}
	if _, err := h.Registry.SyncNativeTools(context.Background(), &mcp.ListToolsResult{Tools: internal}); err != nil {
		t.Fatal(err)
	}
	h.Config.ValidateProxyCalls = true
	logs := captureLogs(t)
	server := mcp.NewServer(&mcp.Implementation{Name: "wire", Version: "1"}, nil)
	h.Register(server)

	inR, inW := io.Pipe()
	outR, outW := io.Pipe()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = server.Run(ctx, &mcp.IOTransport{
			Reader: &logging.WireTapReader{Rc: inR, Ctx: ctx},
			Writer: &logging.WireTapWriter{Wc: outW, Ctx: ctx},
		})
		_ = outW.Close()
	}()
	t.Cleanup(func() {
		cancel()
		_ = inW.Close()
		_ = outR.Close()
		<-done
	})

	responses := json.NewDecoder(outR)
	var answered strings.Builder
	send := func(frame string, id float64) {
		t.Helper()
		if _, err := io.WriteString(inW, frame+"\n"); err != nil {
			t.Fatal(err)
		}
		for id != 0 {
			var msg map[string]any
			if err := responses.Decode(&msg); err != nil {
				t.Fatalf("no response to request %v: %v", id, err)
			}
			raw, err := json.Marshal(msg)
			if err != nil {
				t.Fatal(err)
			}
			answered.Write(raw)
			if msg["id"] == id {
				return
			}
		}
	}
	send(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},`+
		`"clientInfo":{"name":"c","version":"1"}}}`, 1)
	send(`{"jsonrpc":"2.0","method":"notifications/initialized","params":{}}`, 0)
	send(`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"align_tools","arguments":`+
		`{"query":"read the file contents","server_name":"fs","user_prompt":"zzwireargs"},`+
		`"_meta":{"magictools/user_prompt":"zzwiremeta"}}}`, 2)
	send(`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"align_tools","arguments":`+
		`{"query":"read the file contents","user_prompt":{"zzwireobject":1}}}}`, 3)
	send(`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"call_proxy","arguments":`+
		`{"urn":"magictools:align_tools","arguments":{"query":"read the file","user_prompt":"zzwireproxy"}}}}`, 4)
	send(`{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"call_proxy","arguments":`+
		`"{\"urn\":\"magictools:align_tools\",\"arguments\":{\"query\":\"read\",\"user_prompt\":\"zzwirestring\"}}"}}`, 5)
	send(`{"jsonrpc":"2.0","id":6,"method":"tools/list","params":{}}`, 6)
	// Refused for the missing query: the error holds the caller's arguments.
	send(`{"jsonrpc":"2.0","id":7,"method":"tools/call","params":{"name":"call_proxy","arguments":`+
		`{"urn":"magictools:align_tools","arguments":{"user_prompt":"zzwireinvalid"}}}}`, 7)
	send(`{"jsonrpc":"2.0","id":8,"method":"tools/call","params":{"name":"magictools:align_tools","arguments":`+
		`{"user_prompt":"zzwirenamespaced"}}}`, 8)
	send(`{"jsonrpc":"2.0","id":9,"method":"tools/call","params":{"name":"call_proxy","arguments":"zzkeeprepair"}}`, 9)

	log := logs.String()
	if !strings.Contains(log, "[WIRE-IN]") || !strings.Contains(log, "[WIRE-OUT]") {
		t.Fatal("FAIL [W16] the capture holds no wire lines")
	}
	if !strings.Contains(log, "[REDACTED]") || !strings.Contains(log, "read the file contents") {
		t.Error("FAIL [W8] the wire log lost the frame's other detail, or redacted nothing")
	}
	if !strings.Contains(answered.String(), `"user_prompt"`) {
		t.Error("FAIL [W16] tools/list no longer shows the user_prompt property")
	}
	if !hasRecord(log, exhausted, "magictools:align_tools", "[REDACTED]") {
		t.Error("FAIL [W17] the repair record lost its payload, or is missing")
	}
	if !hasRecord(log, exhausted, "zzkeeprepair") {
		t.Error("FAIL [W18] a payload without a prompt is not logged as received")
	}
	if !hasRecord(log, "pre-flight firewall", "WITHHELD") {
		t.Error("FAIL [W19] the validation warning is missing, or was not withheld")
	}
	if !strings.Contains(answered.String(), "zzwireinvalid") {
		t.Error("FAIL [W20] the caller no longer gets its own arguments back")
	}
	wireSecretsAbsent(t, log, answered.String())
}
