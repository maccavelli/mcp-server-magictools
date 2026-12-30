package client

// 0062 rows RC13 and RC24: a child's environment is this process's environment, then the server's servers[].env,
// with no name stripped or special-cased.

import (
	"strings"
	"testing"

	"github.com/maccavelli/mcp-server-magictools/internal/config"
)

// lastValue is the value a child sees for key: the last KEY= entry wins, as os/exec deduplicates.
func lastValue(env []string, key string) (string, bool) {
	val, found := "", false
	for _, e := range env {
		if v, ok := strings.CutPrefix(e, key+"="); ok {
			val, found = v, true
		}
	}
	return val, found
}

// TestChildEnvironmentInheritsThenOverlays: a neutral variable set in the test process reaches the child's
// environment, and the same key in servers[].env overrides it.
func TestChildEnvironmentInheritsThenOverlays(t *testing.T) {
	const inherited, overlaid = "MAGICTOOLS_0062_INHERITED", "MAGICTOOLS_0062_OVERLAID"
	t.Setenv(inherited, "from-parent")
	t.Setenv(overlaid, "from-parent")

	m := &WarmRegistry{Config: &config.Config{}}
	if err := m.AttachProcessTable(newFakeProcessTable(t, SelfInfo{PID: 4321, PPID: 1, Start: 99}), t.TempDir()); err != nil {
		t.Fatal(err)
	}
	env := m.prepareProcessEnvironment("svc", map[string]string{overlaid: "from-servers-env", "MAGICTOOLS_0062_OWN": "own"}, 0, 0, 0)

	if v, ok := lastValue(env, inherited); !ok || v != "from-parent" {
		t.Errorf("FAIL [RC13] %s = %q (present %v), want the parent's value inherited", inherited, v, ok)
	}
	if v, ok := lastValue(env, overlaid); !ok || v != "from-servers-env" {
		t.Errorf("FAIL [RC24] %s = %q (present %v), want servers[].env to override the parent", overlaid, v, ok)
	}
	if v, ok := lastValue(env, "MAGICTOOLS_0062_OWN"); !ok || v != "own" {
		t.Errorf("FAIL [RC24] MAGICTOOLS_0062_OWN = %q (present %v), want the server's own key passed", v, ok)
	}
}
