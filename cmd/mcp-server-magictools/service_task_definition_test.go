package main

import (
	"context"
	"encoding/xml"
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/maccavelli/go-selfupdate-lib/selfupdate/service/taskscheduler"

	"github.com/maccavelli/mcp-server-magictools/internal/config"
)

// taskDoc decodes the parts of a rendered task definition the 0026-MADR
// decisions fix (D1 to D3, D13).
type taskDoc struct {
	XMLName  xml.Name `xml:"Task"`
	Triggers struct {
		Logon []struct {
			Enabled string `xml:"Enabled"`
			UserID  string `xml:"UserId"`
		} `xml:"LogonTrigger"`
		Time []struct {
			StartBoundary     string `xml:"StartBoundary"`
			Enabled           string `xml:"Enabled"`
			Interval          string `xml:"Repetition>Interval"`
			Duration          string `xml:"Repetition>Duration"`
			StopAtDurationEnd string `xml:"Repetition>StopAtDurationEnd"`
		} `xml:"TimeTrigger"`
	} `xml:"Triggers"`
	Principals []struct {
		UserID    string `xml:"UserId"`
		GroupID   string `xml:"GroupId"`
		LogonType string `xml:"LogonType"`
		RunLevel  string `xml:"RunLevel"`
	} `xml:"Principals>Principal"`
	Settings struct {
		MultipleInstancesPolicy    string `xml:"MultipleInstancesPolicy"`
		DisallowStartIfOnBatteries string `xml:"DisallowStartIfOnBatteries"`
		StopIfGoingOnBatteries     string `xml:"StopIfGoingOnBatteries"`
		AllowHardTerminate         string `xml:"AllowHardTerminate"`
		StartWhenAvailable         string `xml:"StartWhenAvailable"`
		AllowStartOnDemand         string `xml:"AllowStartOnDemand"`
		Enabled                    string `xml:"Enabled"`
		Hidden                     string `xml:"Hidden"`
		ExecutionTimeLimit         string `xml:"ExecutionTimeLimit"`
		RestartInterval            string `xml:"RestartOnFailure>Interval"`
		RestartCount               string `xml:"RestartOnFailure>Count"`
	} `xml:"Settings"`
	Exec []struct {
		Command          string `xml:"Command"`
		Arguments        string `xml:"Arguments"`
		WorkingDirectory string `xml:"WorkingDirectory"`
	} `xml:"Actions>Exec"`
}

func sampleTaskDefinition() windowsTaskDefinition {
	return windowsTaskDefinition{
		User:    `EXAMPLE\user`,
		Command: `C:\Users\user\AppData\Local\Programs\magictools\mcp-server-magictools.exe`,
		Args:    []string{"serve", "--service-env", "MCP_SERVICE_MODE=true"},
		WorkDir: `C:\Users\user\AppData\Local\mcp-server-magictools`,
	}
}

func renderAndDecode(t *testing.T, d windowsTaskDefinition) (string, taskDoc) {
	t.Helper()
	rendered, err := renderWindowsTaskDefinition(d)
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	var doc taskDoc
	if err := xml.Unmarshal([]byte(rendered), &doc); err != nil {
		t.Fatalf("decode rendered definition: %v\n%s", err, rendered)
	}
	return rendered, doc
}

// D1 to D3: principal, logon trigger, settings and action, and a rendering
// the library's own comparison reads as equal to itself.
func TestWindowsTaskDefinitionRendersDecidedFields(t *testing.T) {
	d := sampleTaskDefinition()
	rendered, doc := renderAndDecode(t, d)

	if len(doc.Principals) != 1 {
		t.Fatalf("principals = %d, want 1", len(doc.Principals))
	}
	p := doc.Principals[0]
	if p.UserID != "" || p.GroupID != "" {
		t.Errorf("principal names an account (UserId %q, GroupId %q); D1 leaves it to Task Scheduler", p.UserID, p.GroupID)
	}
	if p.LogonType != "InteractiveToken" || p.RunLevel != "LeastPrivilege" {
		t.Errorf("principal = %q/%q, want InteractiveToken/LeastPrivilege", p.LogonType, p.RunLevel)
	}
	if len(doc.Triggers.Logon) != 1 || doc.Triggers.Logon[0].UserID != d.User || doc.Triggers.Logon[0].Enabled != "true" {
		t.Errorf("logon triggers = %+v, want one enabled trigger for %q", doc.Triggers.Logon, d.User)
	}

	s := doc.Settings
	want := map[string][2]string{
		"ExecutionTimeLimit":         {s.ExecutionTimeLimit, "PT0S"},
		"DisallowStartIfOnBatteries": {s.DisallowStartIfOnBatteries, "false"},
		"StopIfGoingOnBatteries":     {s.StopIfGoingOnBatteries, "false"},
		"MultipleInstancesPolicy":    {s.MultipleInstancesPolicy, "IgnoreNew"},
		"StartWhenAvailable":         {s.StartWhenAvailable, "true"},
		"AllowStartOnDemand":         {s.AllowStartOnDemand, "true"},
		"AllowHardTerminate":         {s.AllowHardTerminate, "true"},
		"Enabled":                    {s.Enabled, "true"},
		"Hidden":                     {s.Hidden, "false"},
	}
	for name, got := range want {
		if got[0] != got[1] {
			t.Errorf("Settings/%s = %q, want %q", name, got[0], got[1])
		}
	}

	if len(doc.Exec) != 1 {
		t.Fatalf("exec actions = %d, want 1", len(doc.Exec))
	}
	e := doc.Exec[0]
	if e.Command != d.Command || e.Arguments != "serve --service-env MCP_SERVICE_MODE=true" || e.WorkingDirectory != d.WorkDir {
		t.Errorf("exec = %+v", e)
	}

	diffs, err := taskscheduler.DiffDefinitions(rendered, rendered)
	if err != nil || len(diffs) != 0 {
		t.Errorf("DiffDefinitions(rendered, rendered) = %v, %v; want no difference", diffs, err)
	}
}

// D13: RestartOnFailure plus a trigger that repeats every minute with no end.
func TestWindowsTaskDefinitionHasRestartTriggers(t *testing.T) {
	_, doc := renderAndDecode(t, sampleTaskDefinition())
	if doc.Settings.RestartInterval != "PT1M" || doc.Settings.RestartCount != "3" {
		t.Errorf("RestartOnFailure = %q x %q, want PT1M x 3", doc.Settings.RestartInterval, doc.Settings.RestartCount)
	}
	if len(doc.Triggers.Time) != 1 {
		t.Fatalf("time triggers = %d, want 1", len(doc.Triggers.Time))
	}
	tt := doc.Triggers.Time[0]
	if tt.Interval != "PT1M" || tt.Duration != "" || tt.Enabled != "true" || tt.StartBoundary == "" {
		t.Errorf("time trigger = %+v, want enabled, repeating PT1M with no duration", tt)
	}
	if doc.Settings.MultipleInstancesPolicy != "IgnoreNew" {
		t.Errorf("MultipleInstancesPolicy = %q, want IgnoreNew so the repeat never starts a second instance", doc.Settings.MultipleInstancesPolicy)
	}
}

// Values that need XML escaping survive a render and a decode unchanged.
func TestWindowsTaskDefinitionEscapes(t *testing.T) {
	d := windowsTaskDefinition{
		User:    `EXAMPLE\üser&<x>`,
		Command: `C:\Program Files\A&B <c>\é\mcp-server-magictools.exe`,
		Args:    []string{"serve", "--service-env", "MCP_SOC_URL=http://localhost:1/mcp?a=1&b=<2>"},
		WorkDir: `C:\Users\ü&<>\AppData\Local\mcp-server-magictools`,
	}
	rendered, doc := renderAndDecode(t, d)
	if doc.Triggers.Logon[0].UserID != d.User || doc.Exec[0].Command != d.Command || doc.Exec[0].WorkingDirectory != d.WorkDir {
		t.Errorf("escaped values did not round-trip: %+v %+v", doc.Triggers.Logon, doc.Exec)
	}
	if !strings.Contains(doc.Exec[0].Arguments, "a=1&b=<2>") {
		t.Errorf("arguments did not round-trip: %q", doc.Exec[0].Arguments)
	}
	if diffs, err := taskscheduler.DiffDefinitions(rendered, rendered); err != nil || len(diffs) != 0 {
		t.Errorf("DiffDefinitions(rendered, rendered) = %v, %v", diffs, err)
	}
}

// An Exec action's path cannot carry a quote (library reconcile.go:76-78).
func TestWindowsTaskDefinitionRefusesQuote(t *testing.T) {
	d := sampleTaskDefinition()
	d.Command = `C:\odd"dir\mcp-server-magictools.exe`
	if _, err := renderWindowsTaskDefinition(d); err == nil {
		t.Fatal("render accepted a command path holding a quote")
	}
}

func TestWindowsTaskDefinitionRefusesIncomplete(t *testing.T) {
	cases := map[string]func(*windowsTaskDefinition){
		"empty user":           func(d *windowsTaskDefinition) { d.User = "" },
		"relative command":     func(d *windowsTaskDefinition) { d.Command = `mcp-server-magictools.exe` },
		"unix command":         func(d *windowsTaskDefinition) { d.Command = "/usr/local/bin/mcp-server-magictools" },
		"relative working dir": func(d *windowsTaskDefinition) { d.WorkDir = `AppData\Local` },
		"drive without slash":  func(d *windowsTaskDefinition) { d.Command = `C:mcp-server-magictools.exe` },
		"empty working dir":    func(d *windowsTaskDefinition) { d.WorkDir = "" },
		"unc without share":    func(d *windowsTaskDefinition) { d.WorkDir = `\\server` },
		"unc trailing slash":   func(d *windowsTaskDefinition) { d.WorkDir = `\\server\` },
		"unc empty server":     func(d *windowsTaskDefinition) { d.WorkDir = `\\\share` },
		"unc too short":        func(d *windowsTaskDefinition) { d.Command = `\\x` },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			d := sampleTaskDefinition()
			mutate(&d)
			if _, err := renderWindowsTaskDefinition(d); err == nil {
				t.Fatalf("render accepted %+v", d)
			}
		})
	}
	unc := sampleTaskDefinition()
	unc.Command = `\\server\share\mcp-server-magictools.exe`
	if _, err := renderWindowsTaskDefinition(unc); err != nil {
		t.Fatalf("render refused a UNC command path: %v", err)
	}
}

// Arguments are joined so CommandLineToArgvW splits them back unchanged.
func TestWindowsTaskArgumentsQuoteLikeCommandLineToArgv(t *testing.T) {
	cases := []struct {
		args []string
		want string
	}{
		{[]string{"serve"}, `serve`},
		{[]string{"a b"}, `"a b"`},
		{[]string{`a"b`}, `"a\"b"`},
		{[]string{`a\b`}, `a\b`},
		{[]string{`a b\`}, `"a b\\"`},
		{[]string{`a\"b`}, `"a\\\"b"`},
		{[]string{""}, `""`},
		{[]string{"serve", "--service-env", "K=v w"}, `serve --service-env "K=v w"`},
	}
	for _, c := range cases {
		if got := windowsCommandLine(c.args); got != c.want {
			t.Errorf("windowsCommandLine(%q) = %s, want %s", c.args, got, c.want)
		}
	}
}

// D3, D4: the default definition carries serve and the service environment
// the SCM registry key used to hold, and runs in the cache directory.
func TestDefaultWindowsTaskDefinitionCarriesServiceEnv(t *testing.T) {
	t.Setenv("MCP_SOC_URL", "http://localhost:47779/mcp")
	orig := configBindAddr
	configBindAddr = func() string { return "localhost:48080" }
	t.Cleanup(func() { configBindAddr = orig })

	d := defaultWindowsTaskDefinition(windowsTaskOptions{BinPath: `C:\bin\mcp-server-magictools.exe`, User: `EXAMPLE\user`})
	wantArgs := []string{
		"serve",
		"--service-env", "MCP_SERVICE_MODE=true",
		"--service-env", "MCP_ENDPOINT_IDE_PORT=localhost:48080",
		"--service-env", "MCP_SOC_URL=http://localhost:47779/mcp",
	}
	if !reflect.DeepEqual(d.Args, wantArgs) {
		t.Errorf("args = %q, want %q", d.Args, wantArgs)
	}
	if d.Command != `C:\bin\mcp-server-magictools.exe` || d.User != `EXAMPLE\user` || d.WorkDir != config.DefaultCacheDir() {
		t.Errorf("definition = %+v", d)
	}
}

// D3: install passes the working directory it resolved; empty means the
// cache directory.
func TestDefaultWindowsTaskDefinitionUsesGivenWorkDir(t *testing.T) {
	d := defaultWindowsTaskDefinition(windowsTaskOptions{BinPath: `C:\bin\m.exe`, User: `EXAMPLE\user`, WorkDir: `D:\work`})
	if d.WorkDir != `D:\work` {
		t.Errorf("WorkDir = %q, want D:\\work", d.WorkDir)
	}
}

// 0062 row RC25: the service environment keys, exactly.
func TestServiceEnvKeysExact(t *testing.T) {
	want := []string{"MCP_SERVICE_MODE", "MCP_ENDPOINT_IDE_PORT", "MCP_SOC_URL"}
	if !reflect.DeepEqual(serviceEnvKeys, want) {
		t.Errorf("FAIL [RC25] serviceEnvKeys = %q, want %q", serviceEnvKeys, want)
	}
}

// D4: serve applies allowlisted --service-env values before it reads any
// configuration, so service mode is in force when the server starts.
func TestServeServiceEnvAppliesAllowlisted(t *testing.T) {
	for _, k := range serviceEnvKeys {
		t.Setenv(k, "") // restored after the test whatever serve sets
	}
	origFlag, origServe := serviceEnvFlag, ServeFunc
	t.Cleanup(func() { serviceEnvFlag, ServeFunc = origFlag, origServe })

	serviceEnvFlag = []string{
		"MCP_SERVICE_MODE=true",
		"MCP_ENDPOINT_IDE_PORT=localhost:48099",
		"MCP_SOC_URL=http://localhost:47779/mcp",
	}
	seen := map[string]string{}
	ServeFunc = func(context.Context, string, string, string, string, bool, bool) error {
		for _, k := range serviceEnvKeys {
			seen[k] = os.Getenv(k)
		}
		seen["service-mode"] = map[bool]string{true: "yes", false: "no"}[config.IsServiceMode()]
		return nil
	}
	if err := serveCmd.RunE(serveCmd, nil); err != nil {
		t.Fatalf("serve: %v", err)
	}
	want := map[string]string{
		"MCP_SERVICE_MODE":      "true",
		"MCP_ENDPOINT_IDE_PORT": "localhost:48099",
		"MCP_SOC_URL":           "http://localhost:47779/mcp",
		"service-mode":          "yes",
	}
	if !reflect.DeepEqual(seen, want) {
		t.Errorf("serve saw %v, want %v", seen, want)
	}
}

// D4: any other key, or a value with no "=", fails serve before the server
// starts, and nothing is set.
func TestServeServiceEnvRefusesUnknownKey(t *testing.T) {
	t.Setenv("PATH", os.Getenv("PATH"))
	t.Setenv("MCP_SERVICE_MODE", "")
	origFlag, origServe := serviceEnvFlag, ServeFunc
	t.Cleanup(func() { serviceEnvFlag, ServeFunc = origFlag, origServe })
	ServeFunc = func(context.Context, string, string, string, string, bool, bool) error {
		t.Fatal("serve started despite a refused --service-env")
		return nil
	}

	bad := [][]string{
		{"PATH=C:\\evil"},
		{"MCP_SERVICE_MODE=true", "MCP_MAGIC_TOOLS_CONFIG_DIR=C:\\x"},
		{"MCP_SERVICE_MODE"},
		{"=true"},
		{"mcp_service_mode=true"},
	}
	for _, entries := range bad {
		serviceEnvFlag = entries
		err := serveCmd.RunE(serveCmd, nil)
		if !errors.Is(err, errServiceEnv) {
			t.Errorf("serve with --service-env %q: err = %v, want errServiceEnv", entries, err)
		}
		if got := os.Getenv("MCP_SERVICE_MODE"); got != "" {
			t.Errorf("serve with --service-env %q set MCP_SERVICE_MODE=%q before refusing", entries, got)
		}
	}
}

// A refused entry is named by its key, or by its position when it has no
// "=", and its value never appears in the error (org rule 007: no secrets in
// logs).
func TestServeServiceEnvErrorOmitsValue(t *testing.T) {
	set := func(string, string) error {
		t.Fatal("a refused entry reached the setter")
		return nil
	}
	err := applyServiceEnv([]string{"SOME_API_TOKEN=s3cr3t-value"}, set)
	if !errors.Is(err, errServiceEnv) || !strings.Contains(err.Error(), "SOME_API_TOKEN") || strings.Contains(err.Error(), "s3cr3t-value") {
		t.Errorf("unknown key: err = %v, want errServiceEnv naming the key and not the value", err)
	}
	err = applyServiceEnv([]string{"MCP_SERVICE_MODE=true", "s3cr3t-pasted-alone"}, set)
	if !errors.Is(err, errServiceEnv) || !strings.Contains(err.Error(), "entry 2") || strings.Contains(err.Error(), "s3cr3t") {
		t.Errorf("no '=': err = %v, want errServiceEnv naming entry 2 and not its text", err)
	}
}

// The flag is hidden, and an array, so a URL holding a comma stays one value.
func TestServeServiceEnvFlagIsHiddenStringArray(t *testing.T) {
	f := serveCmd.Flags().Lookup("service-env")
	if f == nil {
		t.Fatal("serve has no --service-env flag")
	}
	if !f.Hidden || f.Value.Type() != "stringArray" {
		t.Errorf("--service-env hidden=%t type=%s, want hidden stringArray", f.Hidden, f.Value.Type())
	}
}
