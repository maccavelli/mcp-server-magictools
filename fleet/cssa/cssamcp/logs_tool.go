package cssamcp

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/maccavelli/go-mcp-lib/mcp"
	p "github.com/maccavelli/go-mcp-lib/protocol"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/query"
)

// internalLogsToolName is the tool RegisterInternalLogsTool registers.
const internalLogsToolName = "get_internal_logs"

// The ruled bounds of get_internal_logs (row L21): a host may only lower them.
const (
	// defaultLines is the records returned when max_lines is absent, zero or
	// negative, lowered to MaxLines when that is smaller.
	defaultLines = 25
	// maxLinesCeiling is the most records a call returns.
	maxLinesCeiling = 1000
	// maxOutputCeiling is the most bytes of result text, 256 KiB.
	maxOutputCeiling = 256 << 10
)

// The empty-result texts, as fleet/diagnostics returns them.
const (
	noLogs           = "[NO LOGS AVAILABLE]"
	noLogsForSession = "[NO LOGS AVAILABLE FOR SESSION]"
)

// maxDomainBytes bounds the domain named in the description.
const maxDomainBytes = 150

// InternalLogsOptions bound get_internal_logs (A.7; row L21).
type InternalLogsOptions struct {
	// DefaultSource is read when the caller sends no source; empty means the
	// serving process's own source.
	DefaultSource string
	// MaxLines caps max_lines; zero means 1000. A negative value or one above
	// 1000 is a registration error.
	MaxLines int
	// MaxOutputBytes caps the result text; zero means 262,144. A negative
	// value, one above 262,144, or a non-zero one below one 16 KiB record plus
	// the longest truncation line is a registration error.
	MaxOutputBytes int
}

// internalLogsInput is the tool's input (A.11), declared from this type.
type internalLogsInput struct {
	// Source is a managed-server name, "magictools" or "*".
	Source string `json:"source,omitzero" jsonschema:"Optional source: a managed-server name, magictools, or * (absent means the serving process's own source)."`
	// MaxLines asks for this many of the newest records.
	MaxLines int `json:"max_lines,omitzero" jsonschema:"Optional number of the newest records to return; absent, zero or negative means the default."`
	// SessionID keeps only records whose rendered line contains it.
	SessionID string `json:"session_id,omitzero" jsonschema:"Optional session correlation ID; keeps only records whose line contains it."`
}

// truncationLine names how many older matching records the byte cap left out.
func truncationLine(n int) string {
	return fmt.Sprintf("[TRUNCATED: %d older matching records left out by the byte cap]", n)
}

// minOutputBytes is the floor of MaxOutputBytes: one maximum record, the
// longest truncation line (999 left out, since at most 1000 are asked for and
// one is always kept) and the newline between them (row L21's floor).
func minOutputBytes() int {
	return cssa.MaxRecordBytes + len(truncationLine(maxLinesCeiling-1)) + 1
}

func (o InternalLogsOptions) resolved() (InternalLogsOptions, error) {
	switch {
	case o.MaxLines < 0 || o.MaxLines > maxLinesCeiling:
		return o, fmt.Errorf("cssamcp: MaxLines %d is outside 0-%d", o.MaxLines, maxLinesCeiling)
	case o.MaxOutputBytes < 0 || o.MaxOutputBytes > maxOutputCeiling:
		return o, fmt.Errorf("cssamcp: MaxOutputBytes %d is outside 0-%d", o.MaxOutputBytes, maxOutputCeiling)
	case o.MaxOutputBytes != 0 && o.MaxOutputBytes < minOutputBytes():
		return o, fmt.Errorf("cssamcp: MaxOutputBytes %d is below one record and the truncation line, %d", o.MaxOutputBytes, minOutputBytes())
	}
	if o.MaxLines == 0 {
		o.MaxLines = maxLinesCeiling
	}
	if o.MaxOutputBytes == 0 {
		o.MaxOutputBytes = maxOutputCeiling
	}
	return o, nil
}

// RegisterInternalLogsTool registers get_internal_logs on s, reading the logs
// channel through r (section 5; rows L19, L21). domain names the server in
// the description. The input is A.11's: source, max_lines and session_id.
//
// A source of "" or "*" reads the serving process's own ring. A name is read
// only when r's Sources lists it as a managed server; any other name, the
// serving process's own name and "magictools" included on a child, is a tool
// error naming it. The result is text only, one record per line, newest last:
// the newest max_lines matching records (default 25, at most MaxLines), then
// at most MaxOutputBytes of them, the newest whole records kept and one
// truncation line first when the byte cap left any out.
func RegisterInternalLogsTool(s *mcp.Server, r query.Reader, domain string, opts InternalLogsOptions) error {
	if s == nil || r == nil {
		return errors.New("cssamcp: server and reader are required")
	}
	domain = strings.TrimSpace(domain)
	if domain == "" || len(domain) > maxDomainBytes || !utf8.ValidString(domain) {
		return fmt.Errorf("cssamcp: domain must be valid UTF-8 of 1 to %d bytes", maxDomainBytes)
	}
	bounds, err := opts.resolved()
	if err != nil {
		return err
	}
	reg := &mcp.ToolRegistration{Name: internalLogsToolName, Description: description(domain)}
	return mcp.AddTool(s, reg, func(ctx context.Context, _ *mcp.ToolRequest, in internalLogsInput) (*p.CallToolResult, any, error) {
		text, toolErr := internalLogs(ctx, r, in, bounds)
		result, err := textResult(text)
		if err == nil && toolErr {
			result.IsError = p.Present(true)
		}
		return result, nil, err
	})
}

func description(domain string) string {
	return "[DIRECTIVE: " + strings.ToUpper(strings.ReplaceAll(domain, " ", "_")) + " TELEMETRY] Retrieves the " + domain +
		" server's recent log records from its CSSA engine, one record per line, newest last. [PROSE: Use this tool to read internal logs when diagnosing failures or verifying execution telemetry.] Keywords: diagnostic, logs, telemetry, " +
		strings.ReplaceAll(strings.ToLower(domain), " ", "-") + ", cssa"
}

// sourceFor resolves the input's source to the reader's: "" for the serving
// process's own ring, or a managed-server name the reader lists. ok is false
// for an unknown name.
func sourceFor(ctx context.Context, r query.Reader, in internalLogsInput, bounds InternalLogsOptions) (string, bool, error) {
	name := in.Source
	if name == "" {
		name = bounds.DefaultSource
	}
	if name == "" || name == "*" {
		return "", true, nil
	}
	sources, err := r.Sources(ctx)
	if err != nil {
		return "", false, err
	}
	for _, s := range sources {
		if s.ManagedServer != "" && s.ManagedServer == name {
			return name, true, nil
		}
	}
	return name, false, nil
}

// readAll reads every retained record of one logs ring, oldest first, as
// rendered lines.
func readAll(ctx context.Context, r query.Reader, source string) ([]string, error) {
	var lines []string
	var cursor query.Cursor
	for {
		page, err := r.Records(ctx, query.RecordsQuery{Cursor: cursor, Source: source, Channel: query.ChannelLogs, Limit: query.MaxPageRecords})
		if err != nil {
			return nil, err
		}
		for i := range page.Records {
			b, err := page.Records[i].Encode()
			if err != nil {
				return nil, err
			}
			lines = append(lines, string(b))
		}
		if len(page.Records) == 0 || page.Next == "" || page.Next == cursor {
			return lines, nil
		}
		cursor = page.Next
	}
}

// internalLogs is the tool's text, and whether it is a tool error.
func internalLogs(ctx context.Context, r query.Reader, in internalLogsInput, bounds InternalLogsOptions) (string, bool) {
	source, known, err := sourceFor(ctx, r, in, bounds)
	switch {
	case err != nil:
		return "reading the sources failed: " + err.Error(), true
	case !known:
		return fmt.Sprintf("unknown source %q", source), true
	}
	lines, err := readAll(ctx, r, source)
	if err != nil {
		return "reading the logs failed: " + err.Error(), true
	}
	if len(lines) == 0 {
		return noLogs, false
	}
	if in.SessionID != "" {
		matched := lines[:0:0]
		for _, line := range lines {
			if strings.Contains(line, in.SessionID) {
				matched = append(matched, line)
			}
		}
		if len(matched) == 0 {
			return noLogsForSession, false
		}
		lines = matched
	}
	count := in.MaxLines
	if count <= 0 {
		count = min(defaultLines, bounds.MaxLines)
	}
	count = min(count, bounds.MaxLines, len(lines))
	return capped(lines[len(lines)-count:], bounds.MaxOutputBytes), false
}

// capped joins lines, newest last, within limit bytes: every line when they
// fit; otherwise the newest whole lines that fit with one truncation line
// first, naming how many older lines the cap left out.
func capped(lines []string, limit int) string {
	total := len(lines) - 1
	for _, l := range lines {
		total += len(l)
	}
	if total <= limit {
		return strings.Join(lines, "\n")
	}
	kept, size := 0, 0
	for i := len(lines) - 1; i >= 0; i-- {
		next := size + len(lines[i])
		if kept > 0 {
			next++
		}
		if next+len(truncationLine(len(lines)-kept-1))+1 > limit {
			break
		}
		kept, size = kept+1, next
	}
	out := make([]string, 0, kept+1)
	out = append(out, truncationLine(len(lines)-kept))
	out = append(out, lines[len(lines)-kept:]...)
	return strings.Join(out, "\n")
}

func textResult(text string) (*p.CallToolResult, error) {
	block, err := p.ContentBlockFromTextContent(p.TextContent{Type: "text", Text: text})
	if err != nil {
		return nil, err
	}
	return &p.CallToolResult{ResultType: "complete", Content: []p.ContentBlock{block}}, nil
}
