package main

import (
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/maccavelli/mcp-server-magictools/internal/config"
)

// windowsTaskDefinition is the per-user Task Scheduler task that runs the
// service on Windows (docs/decisions/0026-MADR-run-the-windows-service-as-the-logged-in-user.md
// D1 to D3, D13). It is rendered on every OS so its tests run everywhere; only
// Windows registers it.
type windowsTaskDefinition struct {
	// User is the account whose logon starts the task, as DOMAIN\name.
	User string
	// Command is the absolute Windows path of the binary.
	Command string
	// Args are the action's arguments, joined as CommandLineToArgvW splits them.
	Args []string
	// WorkDir is the absolute Windows working directory.
	WorkDir string
	// Disabled renders the task's switch off. Register sets the switch from
	// the definition, so refresh of a stopped task keeps it stopped without
	// a moment enabled (D9, Phase 3 review).
	Disabled bool
}

const (
	// restartStartBoundary anchors the repeating trigger. Any past instant
	// works; a fixed one keeps the rendering deterministic, so refresh
	// compares equal.
	restartStartBoundary = "2000-01-01T00:00:00"
	// The task schema's boolean spellings, and the subcommand the task runs.
	taskTrue        = "true"
	taskFalse       = "false"
	serveSubcommand = "serve"
	// serviceEnvArg is the task action's flag for one service-environment entry.
	serviceEnvArg = "--service-env"
)

// serviceEnvKeys are the only variables `serve --service-env` sets (D4): the
// values the SCM registry key used to carry. None is a secret.
var serviceEnvKeys = []string{"MCP_SERVICE_MODE", "MCP_ENDPOINT_IDE_PORT", "MCP_REC_URL", "MCP_SOC_URL"}

// errServiceEnv marks a refused --service-env value.
var errServiceEnv = errors.New("invalid --service-env")

// windowsTaskOptions are the inputs install and refresh resolve on Windows
// before they render the task: they live in a struct so a later input does
// not change defaultWindowsTaskDefinition's signature.
type windowsTaskOptions struct {
	// BinPath is the absolute Windows path of the binary the task runs.
	BinPath string
	// User is the logged-on account, as DOMAIN\name, whose logon starts the
	// task (D1); the caller resolves it with user.Current().
	User string
	// WorkDir is the action's absolute working directory (D3). Empty means
	// config.DefaultCacheDir().
	WorkDir string
}

// defaultWindowsTaskDefinition is the definition install and refresh render
// for o: `serve` plus the service environment, run in the cache directory
// (D3, D4).
func defaultWindowsTaskDefinition(o windowsTaskOptions) windowsTaskDefinition {
	args := []string{serveSubcommand,
		serviceEnvArg, "MCP_SERVICE_MODE=" + serviceModeTrue,
		serviceEnvArg, "MCP_ENDPOINT_IDE_PORT=" + configBindAddr(),
	}
	if v := resolveRecallURL(); v != "" {
		args = append(args, serviceEnvArg, "MCP_REC_URL="+v)
	}
	if v := resolveSocraticURL(); v != "" {
		args = append(args, serviceEnvArg, "MCP_SOC_URL="+v)
	}
	workDir := o.WorkDir
	if workDir == "" {
		workDir = config.DefaultCacheDir()
	}
	return windowsTaskDefinition{User: o.User, Command: o.BinPath, Args: args, WorkDir: workDir}
}

// renderWindowsTaskDefinition renders d as Task Scheduler XML: an
// interactive-token, least-privilege principal bound to the registering user,
// a logon trigger for d.User, a one-minute repeating trigger, the settings D2
// fixes, and one Exec action. Every value is escaped, and the result is parsed
// before it is returned.
func renderWindowsTaskDefinition(d windowsTaskDefinition) (string, error) {
	if err := d.validate(); err != nil {
		return "", err
	}
	var b strings.Builder
	b.WriteString(`<Task version="1.4" xmlns="http://schemas.microsoft.com/windows/2004/02/mit/task">` + "\n")
	b.WriteString("  <RegistrationInfo><Description>MagicTools MCP orchestrator, run as the logged-in user</Description></RegistrationInfo>\n")
	b.WriteString("  <Triggers>\n")
	b.WriteString("    <LogonTrigger><Enabled>true</Enabled><UserId>" + xmlText(d.User) + "</UserId></LogonTrigger>\n")
	b.WriteString("    <TimeTrigger><StartBoundary>" + restartStartBoundary + "</StartBoundary><Enabled>true</Enabled>" +
		"<Repetition><Interval>PT1M</Interval><StopAtDurationEnd>false</StopAtDurationEnd></Repetition></TimeTrigger>\n")
	b.WriteString("  </Triggers>\n")
	b.WriteString(`  <Principals><Principal id="Author"><LogonType>InteractiveToken</LogonType><RunLevel>LeastPrivilege</RunLevel></Principal></Principals>` + "\n")
	b.WriteString("  <Settings>\n")
	enabled := taskTrue
	if d.Disabled {
		enabled = taskFalse
	}
	for _, s := range [][2]string{
		{"MultipleInstancesPolicy", "IgnoreNew"},
		{"DisallowStartIfOnBatteries", taskFalse},
		{"StopIfGoingOnBatteries", taskFalse},
		{"AllowHardTerminate", taskTrue},
		{"StartWhenAvailable", taskTrue},
		{"AllowStartOnDemand", taskTrue},
		{"Enabled", enabled},
		{"Hidden", taskFalse},
		{"ExecutionTimeLimit", "PT0S"},
	} {
		fmt.Fprintf(&b, "    <%s>%s</%s>\n", s[0], s[1], s[0])
	}
	b.WriteString("    <RestartOnFailure><Interval>PT1M</Interval><Count>3</Count></RestartOnFailure>\n")
	b.WriteString("  </Settings>\n")
	b.WriteString(`  <Actions Context="Author"><Exec><Command>` + xmlText(d.Command) + "</Command><Arguments>" +
		xmlText(windowsCommandLine(d.Args)) + "</Arguments><WorkingDirectory>" + xmlText(d.WorkDir) +
		"</WorkingDirectory></Exec></Actions>\n")
	b.WriteString("</Task>\n")
	if err := wellFormedXML(b.String()); err != nil {
		return "", fmt.Errorf("validate rendered task definition: %w", err)
	}
	return b.String(), nil
}

func (d windowsTaskDefinition) validate() error {
	switch {
	case strings.TrimSpace(d.User) == "":
		return errors.New("task definition: no logon user")
	case !isWindowsAbs(d.Command):
		return fmt.Errorf("task definition: command %q is not an absolute Windows path", d.Command)
	case strings.Contains(d.Command, `"`):
		return fmt.Errorf("task definition: command %q holds a quote, which an Exec action's path cannot carry", d.Command)
	case !isWindowsAbs(d.WorkDir):
		return fmt.Errorf("task definition: working directory %q is not an absolute Windows path", d.WorkDir)
	}
	return nil
}

// isWindowsAbs reports a drive path (C:\...) or a UNC path with a server and
// a share (\\server\share...), whatever OS this runs on.
func isWindowsAbs(p string) bool {
	if rest, ok := strings.CutPrefix(p, `\\`); ok {
		server, tail, found := strings.Cut(rest, `\`)
		share, _, _ := strings.Cut(tail, `\`)
		return found && server != "" && share != ""
	}
	return len(p) >= 3 && isASCIILetter(p[0]) && p[1] == ':' && (p[2] == '\\' || p[2] == '/')
}

func isASCIILetter(c byte) bool { return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') }

// windowsCommandLine joins args so CommandLineToArgvW splits them back
// unchanged: an argument with a space, tab or quote, or an empty one, is
// quoted, and backslashes are doubled only before a quote.
func windowsCommandLine(args []string) string {
	out := make([]string, 0, len(args))
	for _, a := range args {
		out = append(out, windowsQuoteArg(a))
	}
	return strings.Join(out, " ")
}

func windowsQuoteArg(a string) string {
	if a != "" && !strings.ContainsAny(a, " \t\"") {
		return a
	}
	var b strings.Builder
	b.WriteByte('"')
	slashes := 0
	for i := 0; i < len(a); i++ {
		switch c := a[i]; c {
		case '\\':
			slashes++
		case '"':
			b.WriteString(strings.Repeat(`\`, 2*slashes+1))
			b.WriteByte('"')
			slashes = 0
		default:
			b.WriteString(strings.Repeat(`\`, slashes))
			b.WriteByte(c)
			slashes = 0
		}
	}
	b.WriteString(strings.Repeat(`\`, 2*slashes))
	b.WriteByte('"')
	return b.String()
}

// wellFormedXML reads every token of s.
func wellFormedXML(s string) error {
	d := xml.NewDecoder(strings.NewReader(s))
	for {
		if _, err := d.Token(); err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}
			return err
		}
	}
}

// applyServiceEnv validates every KEY=VALUE entry against serviceEnvKeys and
// only then sets them, so a refused entry sets nothing (D4). An error names
// the key, or the entry's position when it has no "=", and never a value.
func applyServiceEnv(entries []string, setenv func(key, value string) error) error {
	type kv struct{ key, value string }
	parsed := make([]kv, 0, len(entries))
	for i, e := range entries {
		key, value, ok := strings.Cut(e, "=")
		if !ok {
			return fmt.Errorf("%w: entry %d is not KEY=VALUE", errServiceEnv, i+1)
		}
		if !isServiceEnvKey(key) {
			return fmt.Errorf("%w: entry %d sets %q; want one of %s", errServiceEnv, i+1, key, strings.Join(serviceEnvKeys, ", "))
		}
		parsed = append(parsed, kv{key, value})
	}
	for _, p := range parsed {
		if err := setenv(p.key, p.value); err != nil {
			return fmt.Errorf("set %s: %w", p.key, err)
		}
	}
	return nil
}

func isServiceEnvKey(key string) bool {
	for _, k := range serviceEnvKeys {
		if key == k {
			return true
		}
	}
	return false
}

// setServiceEnv is the setter serve passes to applyServiceEnv.
var setServiceEnv = os.Setenv
