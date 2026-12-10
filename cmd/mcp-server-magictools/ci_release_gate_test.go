package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// TestCIReleaseNeedsRace fails unless CI has a race job that runs on every
// event, with cgo, and the release job waits for it.
func TestCIReleaseNeedsRace(t *testing.T) {
	root := moduleRootFromCmdTest(t)
	path := filepath.Join(root, ".github", "workflows", "ci.yml")
	src, err := os.ReadFile(path) //nolint:gosec // path is the workflow beside this module, located from the test file
	if err != nil {
		t.Fatalf("jobs: read workflow: %v", err)
	}
	var wf ciWorkflow
	if err := yaml.Unmarshal(src, &wf); err != nil {
		t.Fatalf("jobs: decode workflow: %v", err)
	}

	release, ok := wf.Jobs["release"]
	if !ok {
		t.Errorf("jobs.release: absent")
	} else if !ciNeedsContain(release.Needs, "race") {
		t.Errorf("jobs.release.needs: %v does not contain race", release.Needs)
	}

	job, ok := wf.Jobs["race"]
	if !ok {
		t.Fatal("jobs.race: absent")
	}
	if job.RunsOn != "ubuntu-24.04" {
		t.Errorf("jobs.race.runs-on: got %q, want ubuntu-24.04", job.RunsOn)
	}
	if job.If != nil {
		t.Errorf("jobs.race.if: got %q, want the key absent", *job.If)
	}
	cgo, ok := job.Env["CGO_ENABLED"]
	if !ok || fmt.Sprint(cgo) != "1" {
		t.Errorf("jobs.race.env.CGO_ENABLED: got %v, want 1", cgo)
	}
	if !ciStepsRun(job.Steps, "make race") {
		t.Errorf("jobs.race.steps: none runs %q", "make race")
	}
}

func moduleRootFromCmdTest(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate the test file")
	}
	root := filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil {
		t.Fatalf("module root: %v", err)
	}
	return root
}

func ciNeedsContain(needs []string, want string) bool {
	for _, n := range needs {
		if n == want {
			return true
		}
	}
	return false
}

func ciStepsRun(steps []ciStep, want string) bool {
	for _, s := range steps {
		if strings.TrimSpace(s.Run) == want {
			return true
		}
	}
	return false
}

type ciWorkflow struct {
	Jobs map[string]ciJob `yaml:"jobs"`
}

type ciJob struct {
	RunsOn string         `yaml:"runs-on"`
	If     *string        `yaml:"if"`
	Env    map[string]any `yaml:"env"`
	Needs  []string       `yaml:"needs"`
	Steps  []ciStep       `yaml:"steps"`
}

type ciStep struct {
	Run string `yaml:"run"`
}
