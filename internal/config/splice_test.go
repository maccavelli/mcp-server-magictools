package config

// Tests for 0058-MADR-keep-configure-saves-byte-for-byte-outside-the-changed-keys.md. Each test names the rows it pins.

import (
	"context"
	"errors"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"gopkg.in/yaml.v3"
)

const fixtureStub = "http://127.0.0.1:9"

// fixtureText is the smoke fixture (0045 R1) rendered with a fixed stub address.
func fixtureText(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "scripts", "magictools_smoke", "fixtures", "config.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	return strings.ReplaceAll(string(raw), "{stub}", fixtureStub)
}

// applyText writes initial to a fresh config file, applies patch, and returns the file's bytes afterwards.
func applyText(t *testing.T, initial string, patch ConfigurationPatch) (string, ApplyResult, error) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(initial), 0600); err != nil {
		t.Fatal(err)
	}
	paths, err := ResolvePaths(path)
	if err != nil {
		t.Fatal(err)
	}
	res, applyErr := NewStore(paths).Apply(context.Background(), patch)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data), res, applyErr
}

// mustSplice applies patch to initial and fails unless the save succeeds with exactly want.
func mustSplice(t *testing.T, initial string, patch ConfigurationPatch, want string) {
	t.Helper()
	got, res, err := applyText(t, initial, patch)
	if err != nil {
		t.Fatalf("Apply refused: %v", err)
	}
	if got != want {
		t.Fatalf("saved bytes differ\n got: %q\nwant: %q", got, want)
	}
	if want != initial && !res.Changed {
		t.Fatalf("Changed=false for a save that changed the file")
	}
}

// mustRefuse applies patch to initial and fails unless Apply returns an error and leaves the file unchanged.
func mustRefuse(t *testing.T, initial string, patch ConfigurationPatch) error {
	t.Helper()
	got, _, err := applyText(t, initial, patch)
	if err == nil {
		t.Fatalf("Apply saved; want a refusal. File now: %q", got)
	}
	if got != initial {
		t.Fatalf("a refused save changed the file\n got: %q\nwant: %q", got, initial)
	}
	return err
}

func setLogLevel(v string) ConfigurationPatch {
	return ConfigurationPatch{Runtime: RuntimeConfigPatch{LogLevel: Set(v)}}
}

func setModel(v string) ConfigurationPatch {
	return ConfigurationPatch{Fast: FastTierPatch{Model: Set(v)}}
}

// S1: only the value tokens change; inline comments, their spacing, indentation, blank lines and unknown keys stay.
func TestApplyKeepsBytesScalar(t *testing.T) {
	initial := fixtureText(t)
	want := strings.NewReplacer(
		"  logLevel: INFO\n", "  logLevel: DEBUG\n",
		"    retry_count: 2          #", "    retry_count: 3          #",
		"    timeout_seconds: 120    #", "    timeout_seconds: 90    #",
		"    model: smoke-fixture-fast\n", "    model: smoke-next-fast\n",
	).Replace(initial)
	mustSplice(t, initial, ConfigurationPatch{
		Runtime: RuntimeConfigPatch{LogLevel: Set("DEBUG")},
		Fast:    FastTierPatch{Model: Set("smoke-next-fast"), RetryCount: Set(3), TimeoutSeconds: Set(90)},
	}, want)
}

// S2 (the four shapes that need quoting) and N9 (the old quote style kept).
func TestApplyQuotesScalar(t *testing.T) {
	plain := "configuration:\n  intelligence:\n    model: old # m\n"
	for _, tc := range []struct{ value, token string }{
		{"a: b", "'a: b'"},
		{"*x", "'*x'"},
		{"#x", "'#x'"},
		{"", `""`},
	} {
		t.Run("plain "+strconv.Quote(tc.value), func(t *testing.T) {
			want := strings.Replace(plain, "model: old #", "model: "+tc.token+" #", 1)
			mustSplice(t, plain, setModel(tc.value), want)
			assertModel(t, want, tc.value)
		})
	}
	t.Run("double-quoted kept", func(t *testing.T) {
		initial := "configuration:\n  logFormat: \"json\" # f\n"
		mustSplice(t, initial, ConfigurationPatch{Runtime: RuntimeConfigPatch{LogFormat: Set("text")}},
			"configuration:\n  logFormat: \"text\" # f\n")
	})
	t.Run("single-quoted kept", func(t *testing.T) {
		initial := "configuration:\n  intelligence:\n    model: 'old' # m\n"
		mustSplice(t, initial, setModel("it's"), "configuration:\n  intelligence:\n    model: 'it''s' # m\n")
	})
}

// assertModel decodes text and checks configuration.intelligence.model is the string want.
func assertModel(t *testing.T, text, want string) {
	t.Helper()
	got := decodeIntel(t, text)["model"]
	if s, ok := got.(string); !ok || s != want {
		t.Fatalf("model reads back as %#v (%T), want the string %q", got, got, want)
	}
}

func decodeIntel(t *testing.T, text string) map[string]any {
	t.Helper()
	var doc struct {
		Configuration struct {
			Intelligence map[string]any `yaml:"intelligence"`
		} `yaml:"configuration"`
	}
	if err := yaml.Unmarshal([]byte(text), &doc); err != nil {
		t.Fatalf("saved file does not parse: %v\n%s", err, text)
	}
	return doc.Configuration.Intelligence
}

// S3: a removed key takes its whole entry; the comment above it and the blank lines stay.
func TestApplyRemovesEntry(t *testing.T) {
	initial := "configuration:\n" +
		"  logLevel: INFO\n" +
		"  intelligence:\n" +
		"    provider: p\n" +
		"    # about the key\n" +
		"    api_key: secret # inline\n" +
		"    fallback_models:\n" +
		"      - a\n" +
		"      - b\n" +
		"    model: m\n" +
		"\n" +
		"    retry_count: 2\n"
	want := "configuration:\n" +
		"  logLevel: INFO\n" +
		"  intelligence:\n" +
		"    provider: p\n" +
		"    # about the key\n" +
		"    model: m\n" +
		"\n" +
		"    retry_count: 2\n"
	mustSplice(t, initial, ConfigurationPatch{Fast: FastTierPatch{
		APIKey: Remove[string](), FallbackModels: Remove[[]string](),
	}}, want)
}

// S4 (one line appended after the mapping's last entry, at its keys' indentation) and N12 (patch field order).
func TestApplyAppendsKey(t *testing.T) {
	t.Run("trailing blank line and comment", func(t *testing.T) {
		initial := "configuration:\n  logLevel: INFO\n\n# about other\nother: 1\n"
		mustSplice(t, initial, ConfigurationPatch{Runtime: RuntimeConfigPatch{MCPLogLevel: Set("WARN")}},
			"configuration:\n  logLevel: INFO\n  mcpLogLevel: WARN\n\n# about other\nother: 1\n")
	})
	t.Run("last in the file", func(t *testing.T) {
		initial := "configuration:\n  logLevel: INFO\n"
		mustSplice(t, initial, ConfigurationPatch{Runtime: RuntimeConfigPatch{MCPLogLevel: Set("WARN")}},
			"configuration:\n  logLevel: INFO\n  mcpLogLevel: WARN\n")
	})
	t.Run("two keys in field order", func(t *testing.T) {
		initial := "configuration:\n  logLevel: INFO\n"
		mustSplice(t, initial, ConfigurationPatch{Runtime: RuntimeConfigPatch{
			MCPLogLevel: Set("WARN"), LogFormat: Set("text"),
		}}, "configuration:\n  logLevel: INFO\n  mcpLogLevel: WARN\n  logFormat: text\n")
	})
	t.Run("fixture intelligence and configuration", func(t *testing.T) {
		initial := fixtureText(t)
		want := strings.Replace(initial, "    embedding_dimensionality: 768\n",
			"    embedding_dimensionality: 768\n    organization: acme\n  lruLimit: 7\n", 1)
		mustSplice(t, initial, ConfigurationPatch{
			Runtime: RuntimeConfigPatch{LRULimit: Set(7)},
			Fast:    FastTierPatch{Organization: Set("acme")},
		}, want)
	})
}

// S5: an absent mapping is appended at the end of its parent, one indentation step in, as the file shows.
func TestApplyCreatesMapping(t *testing.T) {
	t.Run("intelligence absent, four-space file", func(t *testing.T) {
		initial := "# head\nconfiguration:\n    logLevel: INFO   # four\nextra: 1\n"
		mustSplice(t, initial, ConfigurationPatch{Fast: FastTierPatch{Provider: Set("ollama")}},
			"# head\nconfiguration:\n    logLevel: INFO   # four\n    intelligence:\n        provider: ollama\nextra: 1\n")
	})
	t.Run("configuration absent", func(t *testing.T) {
		initial := "other: 1\n"
		mustSplice(t, initial, ConfigurationPatch{
			Runtime: RuntimeConfigPatch{LogLevel: Set("DEBUG")},
			Fast:    FastTierPatch{Model: Set("m")},
		}, "other: 1\nconfiguration:\n  logLevel: DEBUG\n  intelligence:\n    model: m\n")
	})
	t.Run("removals only change nothing", func(t *testing.T) {
		initial := "other: 1\n"
		got, res, err := applyText(t, initial, ConfigurationPatch{Fast: FastTierPatch{Model: Remove[string]()}})
		if err != nil || res.Changed || got != initial {
			t.Fatalf("err=%v changed=%v file=%q", err, res.Changed, got)
		}
	})
}

// S6 (flow stays flow, block stays block, empty is []) and N5 (absent and null take the flow form).
func TestApplySequenceForms(t *testing.T) {
	t.Run("flow stays flow", func(t *testing.T) {
		initial := "configuration:\n  pinnedServers: [a, b] # keep\n"
		mustSplice(t, initial, ConfigurationPatch{Runtime: RuntimeConfigPatch{PinnedServers: Set([]string{"x", "y z"})}},
			"configuration:\n  pinnedServers: [x, y z] # keep\n")
	})
	t.Run("block stays block", func(t *testing.T) {
		initial := "configuration:\n  trustServers:\n      - a   # one\n      - b\n  logLevel: INFO\n"
		mustSplice(t, initial, ConfigurationPatch{Runtime: RuntimeConfigPatch{TrustServers: Set([]string{"c", "d"})}},
			"configuration:\n  trustServers:\n      - c\n      - d\n  logLevel: INFO\n")
	})
	t.Run("block emptied", func(t *testing.T) {
		initial := "configuration:\n  trustServers:\n    - a\n  logLevel: INFO\n"
		mustSplice(t, initial, ConfigurationPatch{Runtime: RuntimeConfigPatch{TrustServers: Set([]string{})}},
			"configuration:\n  trustServers: []\n  logLevel: INFO\n")
	})
	t.Run("flow emptied", func(t *testing.T) {
		initial := fixtureText(t)
		mustSplice(t, initial, ConfigurationPatch{Fast: FastTierPatch{FallbackModels: Set([]string{"m1", "m2"})}},
			strings.Replace(initial, "fallback_models: []", "fallback_models: [m1, m2]", 1))
	})
	t.Run("absent takes flow", func(t *testing.T) {
		initial := "configuration:\n  logLevel: INFO\n"
		mustSplice(t, initial, ConfigurationPatch{Runtime: RuntimeConfigPatch{SqueezeBypass: Set([]string{"a"})}},
			"configuration:\n  logLevel: INFO\n  squeezeBypass: [a]\n")
	})
	t.Run("null takes flow", func(t *testing.T) {
		initial := "configuration:\n  ringBufferTargets:\n  logLevel: INFO\n"
		mustSplice(t, initial, ConfigurationPatch{Runtime: RuntimeConfigPatch{RingBufferTargets: Set([]string{"a", "b"})}},
			"configuration:\n  ringBufferTargets: [a, b]\n  logLevel: INFO\n")
	})
	t.Run("tilde takes flow", func(t *testing.T) {
		initial := "configuration:\n  ringBufferTargets: ~ # none\n"
		mustSplice(t, initial, ConfigurationPatch{Runtime: RuntimeConfigPatch{RingBufferTargets: Set([]string{"a"})}},
			"configuration:\n  ringBufferTargets: [a] # none\n")
	})
}

// S7 (an emptied intelligence is removed as one entry) and N7 (inner comments go; the head comment stays).
func TestApplyRemovesEmptyMapping(t *testing.T) {
	initial := "configuration:\n" +
		"  logLevel: INFO\n" +
		"  # head of intelligence\n" +
		"  intelligence:\n" +
		"    # inner one\n" +
		"    provider: p\n" +
		"    # inner two\n" +
		"    model: m\n" +
		"  # a configuration comment\n" +
		"  logFormat: json\n"
	want := "configuration:\n" +
		"  logLevel: INFO\n" +
		"  # head of intelligence\n" +
		"  # a configuration comment\n" +
		"  logFormat: json\n"
	mustSplice(t, initial, ConfigurationPatch{Fast: FastTierPatch{Provider: Remove[string](), Model: Remove[string]()}}, want)
}

// S8 (refused shapes, naming the key and the shape, the file unchanged); the scalar and {} parents of N4; the
// kind changes of N5; the duplicate of N13d.
func TestApplyRefusesUnplaceableShapes(t *testing.T) {
	seq := func(v ...string) ConfigurationPatch {
		return ConfigurationPatch{Runtime: RuntimeConfigPatch{PinnedServers: Set(v)}}
	}
	for _, tc := range []struct {
		name, initial string
		patch         ConfigurationPatch
		key, shape    string
	}{
		{"flow mapping", "configuration: {logLevel: INFO}\n", setLogLevel("DEBUG"), "configuration", shapeFlowMapping},
		{"empty flow mapping", "configuration: {}\n", setLogLevel("DEBUG"), "configuration", shapeFlowMapping},
		{"scalar parent", "configuration: 5\n", setLogLevel("DEBUG"), "configuration", shapeScalarForMapping},
		{"anchor on value", "configuration:\n  logLevel: &a INFO\n", setLogLevel("DEBUG"), "configuration.logLevel", shapeAnchor},
		{"alias value", "base: &b INFO\nconfiguration:\n  logLevel: *b\n", setLogLevel("DEBUG"), "configuration.logLevel", shapeAlias},
		{"anchor on mapping", "configuration: &c\n  logLevel: INFO\n", setLogLevel("DEBUG"), "configuration", shapeAnchor},
		{"block scalar", "configuration:\n  logLevel: |\n    INFO\n", setLogLevel("DEBUG"), "configuration.logLevel", shapeBlockScalar},
		{"multi-line plain", "configuration:\n  logLevel: IN\n    FO\n", setLogLevel("DEBUG"), "configuration.logLevel", shapeMultiline},
		{"block scalar removed", "configuration:\n  logLevel: >\n    INFO\n", ConfigurationPatch{Runtime: RuntimeConfigPatch{LogLevel: Remove[string]()}}, "configuration.logLevel", shapeBlockScalar},
		{"non-specific tag", "configuration:\n  logLevel: ! INFO\n", setLogLevel("DEBUG"), "configuration.logLevel", shapeTag},
		{"non-specific tag on a list", "configuration:\n  pinnedServers: ! [a]\n", seq("x"), "configuration.pinnedServers", shapeTag},
		{"multi-line quoted flow item", "configuration:\n  pinnedServers: ['a\n    b']\n", seq("x"), "configuration.pinnedServers", shapeMultiline},
		{"null on the line after its key", "configuration:\n  ~\n", setLogLevel("DEBUG"), "configuration", shapeValueNextLine},
		{"duplicate key", "configuration:\n  logLevel: INFO\n  logLevel: WARN\n", setLogLevel("DEBUG"), "configuration.logLevel", shapeDuplicate},
		{"explicit tag", "configuration:\n  logLevel: !!str INFO\n", setLogLevel("DEBUG"), "configuration.logLevel", shapeTag},
		{"scalar to list", "configuration:\n  pinnedServers: a\n", seq("x"), "configuration.pinnedServers", shapeScalarForList},
		{"list to scalar", "configuration:\n  logLevel: [a]\n", setLogLevel("DEBUG"), "configuration.logLevel", shapeListForScalar},
		{"list parent", "configuration: [a]\n", setLogLevel("DEBUG"), "configuration", shapeListForMapping},
		{"mapping to scalar", "configuration:\n  logLevel: {a: 1}\n", setLogLevel("DEBUG"), "configuration.logLevel", shapeMappingForValue},
		{"explicit key removed", "configuration:\n  logFormat: json\n  ? logLevel\n  : INFO\n", ConfigurationPatch{Runtime: RuntimeConfigPatch{LogLevel: Remove[string]()}}, "configuration.logLevel", shapeKeyForm},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := mustRefuse(t, tc.initial, tc.patch)
			var shapeErr *ShapeError
			if !errors.As(err, &shapeErr) {
				t.Fatalf("refused with %v, want a *ShapeError", err)
			}
			if shapeErr.Key != tc.key || shapeErr.Shape != tc.shape {
				t.Fatalf("refused for %q (%s), want %q (%s)", shapeErr.Key, shapeErr.Shape, tc.key, tc.shape)
			}
			if !strings.Contains(err.Error(), tc.key) || !strings.Contains(err.Error(), tc.shape) {
				t.Fatalf("message %q does not name the key and the shape", err)
			}
		})
	}
}

// S8, amended 2026-12-22: each refused shape has its own name.
func TestShapeNamesAreDistinct(t *testing.T) {
	if shapeBlockScalar != "a block scalar" || shapeMultiline != "a multi-line scalar" {
		t.Fatalf("block %q, multi-line %q; want \"a block scalar\" and \"a multi-line scalar\"", shapeBlockScalar, shapeMultiline)
	}
	seen := map[string]bool{}
	for _, name := range []string{
		shapeFlowMapping, shapeAnchor, shapeAlias, shapeBlockScalar, shapeMultiline, shapeDuplicate, shapeTag,
		shapeScalarForMapping, shapeListForMapping, shapeScalarForList, shapeListForScalar, shapeMappingForValue,
		shapeKeyForm, shapeValueNextLine, shapeMerge,
	} {
		if seen[name] {
			t.Fatalf("two shapes are both named %q", name)
		}
		seen[name] = true
	}
}

// N2, amended 2026-12-22: in a flow collection a quote opens a quoted scalar only at a token start.
func TestApplyFlowQuoteInPlainItem(t *testing.T) {
	pinned := func(v ...string) ConfigurationPatch {
		return ConfigurationPatch{Runtime: RuntimeConfigPatch{PinnedServers: Set(v)}}
	}
	t.Run("apostrophe item keeps the comment", func(t *testing.T) {
		mustSplice(t, "configuration:\n  pinnedServers: [it's] # owner's ]\n  logLevel: INFO\n", pinned("x"),
			"configuration:\n  pinnedServers: [x] # owner's ]\n  logLevel: INFO\n")
	})
	t.Run("apostrophe items saved", func(t *testing.T) {
		mustSplice(t, "configuration:\n  pinnedServers: [it's, b] # don't\n  logLevel: INFO\n", pinned("x"),
			"configuration:\n  pinnedServers: [x] # don't\n  logLevel: INFO\n")
	})
	t.Run("quoted items with ] and #", func(t *testing.T) {
		mustSplice(t, "configuration:\n  pinnedServers: ['a]b', \"c # d\"] # e\n", pinned("x"),
			"configuration:\n  pinnedServers: [x] # e\n")
	})
	t.Run("quoted value after a quoted key's colon", func(t *testing.T) {
		mustSplice(t, "configuration:\n  pinnedServers: [{\"k\":'v # ]'}] # e\n", pinned("x"),
			"configuration:\n  pinnedServers: [x] # e\n")
	})
	t.Run("apostrophe item as the last sibling of an append", func(t *testing.T) {
		mustSplice(t, "configuration:\n  pinnedServers: [it's]\n",
			ConfigurationPatch{Runtime: RuntimeConfigPatch{MCPLogLevel: Set("WARN")}},
			"configuration:\n  pinnedServers: [it's]\n  mcpLogLevel: WARN\n")
	})
}

// S4, amended 2026-12-22: the mapping's last sibling, whatever its shape, never blocks an append.
func TestApplyAppendsAfterAnyLastSibling(t *testing.T) {
	mcp := ConfigurationPatch{Runtime: RuntimeConfigPatch{MCPLogLevel: Set("WARN")}}
	const add = "  mcpLogLevel: WARN\n"
	for _, tc := range []struct{ name, before, after string }{
		{"anchor", "configuration:\n  logLevel: INFO\n  custom: &x foo\n", ""},
		{"alias", "base: &b foo\nconfiguration:\n  logLevel: INFO\n  custom: *b\n", ""},
		{"explicit tag", "configuration:\n  logLevel: INFO\n  custom: !!str foo\n", ""},
		{"non-specific tag", "configuration:\n  logLevel: INFO\n  custom: ! foo\n", ""},
		{"block scalar, clip", "configuration:\n  notes: |\n    hi\n    # not a comment\n", "\n# trailing\n"},
		{"block scalar, keep", "configuration:\n  notes: |+\n    hi\n\n\n", "next: 1\n"},
		{"block scalar, strip", "configuration:\n  notes: >-\n    a\n    b\n", ""},
		{"multi-line plain", "configuration:\n  custom: a\n    b\n", "    # c\n"},
		{"multi-line quoted", "configuration:\n  custom: \"a\n    # b]\"\n", ""},
		{"nested anchor", "configuration:\n  servers:\n    - name: a\n      args: &y [x]\n", "# end\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mustSplice(t, tc.before+tc.after, mcp, tc.before+add+tc.after)
		})
	}
}

// N16: lines are counted where yaml.v3 counts them, so such files save.
func TestApplyCountsYAMLLineBreaks(t *testing.T) {
	for _, tc := range []struct{ name, brk string }{
		{"lone CR", "\r"},
		{"NEL", "\u0085"},
		{"LS", "\u2028"},
		{"PS", "\u2029"},
	} {
		t.Run(tc.name+" in a quoted value above", func(t *testing.T) {
			initial := "other: \"a" + tc.brk + "b\" # o\nconfiguration:\n  logLevel: INFO\n"
			mustSplice(t, initial, setLogLevel("DEBUG"), strings.Replace(initial, "INFO", "DEBUG", 1))
		})
	}
	t.Run("append after a line ending in LS", func(t *testing.T) {
		mustSplice(t, "configuration:\n  logLevel: INFO\u2028",
			ConfigurationPatch{Runtime: RuntimeConfigPatch{MCPLogLevel: Set("WARN")}},
			"configuration:\n  logLevel: INFO\u2028  mcpLogLevel: WARN\u2028")
	})
}

// N17: a key supplied by a merge key whose splice leaves another value is refused, naming the merge.
func TestApplyRefusesMergedKey(t *testing.T) {
	const initial = "base: &b\n  logLevel: INFO\nconfiguration:\n  <<: *b\n"
	t.Run("merged key removed", func(t *testing.T) {
		err := mustRefuse(t, initial, ConfigurationPatch{Runtime: RuntimeConfigPatch{LogLevel: Remove[string]()}})
		var shapeErr *ShapeError
		if !errors.As(err, &shapeErr) || shapeErr.Key != "configuration.logLevel" || shapeErr.Shape != shapeMerge {
			t.Fatalf("refused with %v, want a *ShapeError for configuration.logLevel (%s)", err, shapeMerge)
		}
		if !strings.Contains(err.Error(), "merge") {
			t.Fatalf("message %q does not name the merge", err)
		}
	})
	t.Run("merged key set", func(t *testing.T) {
		mustSplice(t, initial, setLogLevel("DEBUG"), initial+"  logLevel: DEBUG\n")
	})
}

// S9: a splice that does not decode to the patched values is refused, naming the first differing path.
func TestApplyRefusesMismatch(t *testing.T) {
	faultEdits = func(edits []textEdit) {
		for i := range edits {
			edits[i].text = strings.ReplaceAll(edits[i].text, "DEBUG", "WARN")
		}
	}
	t.Cleanup(func() { faultEdits = nil })
	err := mustRefuse(t, "configuration:\n  logLevel: INFO\n", setLogLevel("DEBUG"))
	if !strings.Contains(err.Error(), "configuration.logLevel") {
		t.Fatalf("refusal %q does not name configuration.logLevel", err)
	}
}

// S10 (line endings, BOM, no final newline kept) and N10 (mixed endings; an append after a last line with none).
func TestApplyKeepsLineEndings(t *testing.T) {
	mcp := ConfigurationPatch{Runtime: RuntimeConfigPatch{MCPLogLevel: Set("WARN")}}
	for _, tc := range []struct {
		name, initial, want string
		patch               ConfigurationPatch
	}{
		{"crlf", "configuration:\r\n  logLevel: INFO\r\n", "configuration:\r\n  logLevel: DEBUG\r\n  mcpLogLevel: WARN\r\n",
			ConfigurationPatch{Runtime: RuntimeConfigPatch{LogLevel: Set("DEBUG"), MCPLogLevel: Set("WARN")}}},
		{"bom", "\ufeffconfiguration:\n  logLevel: INFO\n", "\ufeffconfiguration:\n  logLevel: DEBUG\n", setLogLevel("DEBUG")},
		{"bom, configuration created", "\ufeffother: 1\n", "\ufeffother: 1\nconfiguration:\n  logLevel: DEBUG\n", setLogLevel("DEBUG")},
		{"no final newline", "configuration:\n  logLevel: INFO", "configuration:\n  logLevel: DEBUG", setLogLevel("DEBUG")},
		{"mixed, after crlf", "configuration:\n  logLevel: INFO\n  logFormat: json\r\n",
			"configuration:\n  logLevel: INFO\n  logFormat: json\r\n  mcpLogLevel: WARN\r\n", mcp},
		{"mixed, after lf", "configuration:\r\n  logLevel: INFO\r\n  logFormat: json\n",
			"configuration:\r\n  logLevel: INFO\r\n  logFormat: json\n  mcpLogLevel: WARN\n", mcp},
		{"append after no final newline", "configuration:\r\n  logLevel: INFO",
			"configuration:\r\n  logLevel: INFO\r\n  mcpLogLevel: WARN", mcp},
	} {
		t.Run(tc.name, func(t *testing.T) { mustSplice(t, tc.initial, tc.patch, tc.want) })
	}
}

// N1: a string keeps its type on save; int, bool and float fields render plain.
func TestApplyKeepsStringType(t *testing.T) {
	initial := "configuration:\n  intelligence:\n    organization: acme # org\n"
	for _, value := range []string{"true", "null", "~", "123", "0123", "0x1F", "1e3", "", "no"} {
		t.Run(strconv.Quote(value), func(t *testing.T) {
			got, _, err := applyText(t, initial, ConfigurationPatch{Fast: FastTierPatch{Organization: Set(value)}})
			if err != nil {
				t.Fatalf("Apply refused: %v", err)
			}
			v := decodeIntel(t, got)["organization"]
			if s, ok := v.(string); !ok || s != value {
				t.Fatalf("organization reads back as %#v (%T), want the string %q; file: %q", v, v, value, got)
			}
		})
	}
	t.Run("int bool float plain", func(t *testing.T) {
		in := "configuration:\n  scoreThreshold: 0.3\n  intelligence:\n    retry_count: 1\n    vector_enabled: false\n"
		mustSplice(t, in, ConfigurationPatch{
			Runtime:   RuntimeConfigPatch{ScoreThreshold: Set(0.5)},
			Fast:      FastTierPatch{RetryCount: Set(4)},
			Embedding: EmbeddingPatch{VectorEnabled: Set(true)},
		}, "configuration:\n  scoreThreshold: 0.5\n  intelligence:\n    retry_count: 4\n    vector_enabled: true\n")
	})
}

// N2: the old token's span, for escaped and doubled quotes, a tab separator, and a non-ASCII character before it.
func TestApplyFindsTokenSpan(t *testing.T) {
	for _, tc := range []struct{ name, old, token string }{
		{"escaped double quote", `"a\"b # c"  # x`, `"z"  # x`},
		{"doubled single quote", `'it''s' # x`, `'z' # x`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			initial := "configuration:\n  intelligence:\n    model: " + tc.old + "\n"
			mustSplice(t, initial, setModel("z"), "configuration:\n  intelligence:\n    model: "+tc.token+"\n")
		})
	}
	t.Run("tab separator", func(t *testing.T) {
		mustSplice(t, "configuration:\n  logLevel:\tINFO # x\n", setLogLevel("DEBUG"), "configuration:\n  logLevel:\tDEBUG # x\n")
	})
	t.Run("non-ASCII before the column", func(t *testing.T) {
		src := newSource([]byte("k:\n  é: é-val\n"))
		got, err := src.offset(2, 6)
		if err != nil || got != 3+6 {
			t.Fatalf("offset(2, 6) = %d, %v; want byte %d", got, err, 3+6)
		}
	})
}

// N3: bytes outside the edit spans that differ from the original refuse the save.
func TestApplyRefusesBytesOutsideSpans(t *testing.T) {
	faultOutput = func(out []byte) []byte {
		return []byte(strings.Replace(string(out), "\n\n", "\n", 1))
	}
	t.Cleanup(func() { faultOutput = nil })
	err := mustRefuse(t, fixtureText(t), setLogLevel("DEBUG"))
	if !strings.Contains(err.Error(), "outside the changed keys") {
		t.Fatalf("refusal %q is not the outside-the-spans check", err)
	}
}

// N4: a null parent gets a block mapping begun on the next line.
func TestApplyFillsNullParent(t *testing.T) {
	t.Run("empty configuration", func(t *testing.T) {
		mustSplice(t, "configuration:\nother: 1\n", setLogLevel("DEBUG"), "configuration:\n  logLevel: DEBUG\nother: 1\n")
	})
	t.Run("tilde configuration", func(t *testing.T) {
		mustSplice(t, "configuration: ~ # c\n", setLogLevel("DEBUG"), "configuration:  # c\n  logLevel: DEBUG\n")
	})
	t.Run("null intelligence", func(t *testing.T) {
		mustSplice(t, "configuration:\n  intelligence:\n  logLevel: INFO\n", setModel("m"),
			"configuration:\n  intelligence:\n    model: m\n  logLevel: INFO\n")
	})
}

// N6: configuration emptied by removals reads back as an empty mapping.
func TestApplyEmptiesConfiguration(t *testing.T) {
	t.Run("last key removed", func(t *testing.T) {
		mustSplice(t, "configuration:  # cfg\n  logLevel: INFO\nother: 1\n",
			ConfigurationPatch{Runtime: RuntimeConfigPatch{LogLevel: Remove[string]()}},
			"configuration: {}  # cfg\nother: 1\n")
	})
	t.Run("intelligence emptied", func(t *testing.T) {
		mustSplice(t, "configuration:\n  intelligence:\n    provider: p\n",
			ConfigurationPatch{Fast: FastTierPatch{Provider: Remove[string]()}}, "configuration: {}\n")
	})
}

// N8: a value with a line break is written double-quoted on one line; invalid UTF-8 is refused. Amended 2026-12-22:
// a line break is every break yaml.v3 reads as one (LF, CR, NEL, LS, PS), in a value or a list item.
func TestApplyMultilineValue(t *testing.T) {
	initial := "configuration:\n  intelligence:\n    model: old\n"
	mustSplice(t, initial, setModel("x\ny"), "configuration:\n  intelligence:\n    model: \"x\\ny\"\n")
	err := mustRefuse(t, initial, setModel("bad\xff"))
	if !strings.Contains(err.Error(), "configuration.intelligence.model") {
		t.Fatalf("refusal %q does not name the key", err)
	}
	for _, tc := range []struct{ name, value, token string }{
		{"NEL", "a\u0085b", `"a\Nb"`},
		{"LS", "a\u2028b", `"a\Lb"`},
		{"PS", "a\u2029b", `"a\Pb"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			want := "configuration:\n  intelligence:\n    model: " + tc.token + "\n"
			mustSplice(t, initial, setModel(tc.value), want)
			assertModel(t, want, tc.value)
		})
	}
	t.Run("list item with LS", func(t *testing.T) {
		mustSplice(t, "configuration:\n  pinnedServers: [a]\n",
			ConfigurationPatch{Runtime: RuntimeConfigPatch{PinnedServers: Set([]string{"x\u2028y"})}},
			"configuration:\n  pinnedServers: [\"x\\Ly\"]\n")
	})
	t.Run("second save after an LS value", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "config.yaml")
		start := "configuration:\n  intelligence:\n    model: old\n    provider: p\n  logLevel: INFO\nextra: 1\n"
		if err := os.WriteFile(path, []byte(start), 0600); err != nil {
			t.Fatal(err)
		}
		paths, err := ResolvePaths(path)
		if err != nil {
			t.Fatal(err)
		}
		store := NewStore(paths)
		if _, err := store.Apply(context.Background(), setModel("a\u2028b")); err != nil {
			t.Fatalf("first save: %v", err)
		}
		if _, err := store.Apply(context.Background(), ConfigurationPatch{Fast: FastTierPatch{Provider: Set("q")}}); err != nil {
			t.Fatalf("second save: %v", err)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		want := "configuration:\n  intelligence:\n    model: \"a\\Lb\"\n    provider: q\n  logLevel: INFO\nextra: 1\n"
		if string(data) != want {
			t.Fatalf("after two saves\n got: %q\nwant: %q", data, want)
		}
	})
}

// N11: numbers render as yaml.v3 renders the typed value; an integral float is an integer token.
func TestApplyNumberTokens(t *testing.T) {
	initial := "configuration:\n  scoreThreshold: 0.5 # s\n  confidenceGap: 0.1\n"
	want := "configuration:\n  scoreThreshold: 1 # s\n  confidenceGap: 1e-07\n"
	mustSplice(t, initial, ConfigurationPatch{Runtime: RuntimeConfigPatch{
		ScoreThreshold: Set(1.0), ConfidenceGap: Set(1e-7),
	}}, want)
	var doc struct {
		Configuration struct {
			ScoreThreshold float64 `yaml:"scoreThreshold"`
		} `yaml:"configuration"`
	}
	if err := yaml.Unmarshal([]byte(want), &doc); err != nil || doc.Configuration.ScoreThreshold != 1.0 {
		t.Fatalf("scoreThreshold reads back as %v, %v", doc.Configuration.ScoreThreshold, err)
	}
}

// N13a-N13c, N13d (a duplicate elsewhere), N13e and N13f: the decided-unchanged edge files.
func TestApplyEdgeFiles(t *testing.T) {
	t.Run("absent", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "config.yaml")
		paths, err := ResolvePaths(path)
		if err != nil {
			t.Fatal(err)
		}
		_, err = NewStore(paths).Apply(context.Background(), setLogLevel("DEBUG"))
		if err == nil || !strings.Contains(err.Error(), "read existing config failed") {
			t.Fatalf("Apply on an absent file: %v", err)
		}
		if _, statErr := os.Stat(path); !errors.Is(statErr, os.ErrNotExist) {
			t.Fatalf("Apply created the absent file: %v", statErr)
		}
	})
	for _, tc := range []struct{ name, initial, message string }{
		{"empty", "", "not a valid YAML mapping"},
		{"comments-only", "# only a comment\n", "not a valid YAML mapping"},
		{"malformed", "configuration: [\n", "parse existing YAML failed"},
		{"tab-indent", "configuration:\n\tlogLevel: INFO\n", "parse existing YAML failed"},
		{"duplicate elsewhere", "other: 1\nother: 2\nconfiguration:\n  logLevel: INFO\n", "already defined"},
		{"duplicate elsewhere, no change", "other: 1\nother: 2\nconfiguration:\n  logLevel: DEBUG\n", "already defined"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := mustRefuse(t, tc.initial, setLogLevel("DEBUG"))
			if !strings.Contains(err.Error(), tc.message) {
				t.Fatalf("refusal %q, want %q", err, tc.message)
			}
		})
	}
	t.Run("multi-document", func(t *testing.T) {
		mustSplice(t, "configuration:\n  logLevel: INFO\n---\nsecond: doc\n", setLogLevel("DEBUG"),
			"configuration:\n  logLevel: DEBUG\n---\nsecond: doc\n")
	})
	t.Run("mode", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("POSIX mode bits")
		}
		path := filepath.Join(t.TempDir(), "config.yaml")
		if err := os.WriteFile(path, []byte("configuration:\n  logLevel: INFO\n"), 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(path, 0644); err != nil {
			t.Fatal(err)
		}
		paths, err := ResolvePaths(path)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := NewStore(paths).Apply(context.Background(), setLogLevel("DEBUG")); err != nil {
			t.Fatal(err)
		}
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != 0600 {
			t.Fatalf("mode after save %v, want 0600", info.Mode().Perm())
		}
	})
}

// N15: a patch that changes no byte does not write and reports Changed=false. Amended 2026-12-22: a key whose new
// typed value equals its old decoded value keeps its old bytes.
func TestApplySameValueNoWrite(t *testing.T) {
	const plain = "configuration:\n  logLevel: INFO   # keep\n"
	for _, tc := range []struct {
		name, text string
		patch      ConfigurationPatch
	}{
		{"same value", plain, setLogLevel("INFO")},
		{"absent key removed", plain, ConfigurationPatch{Runtime: RuntimeConfigPatch{MCPLogLevel: Remove[string]()}}},
		{"same float, other token", "configuration:\n  scoreThreshold: 0.50 # s\n",
			ConfigurationPatch{Runtime: RuntimeConfigPatch{ScoreThreshold: Set(0.5)}}},
		{"int token, equal float", "configuration:\n  scoreThreshold: 1\n",
			ConfigurationPatch{Runtime: RuntimeConfigPatch{ScoreThreshold: Set(1.0)}}},
		{"same block list with item comments", "configuration:\n  trustServers:\n    - a  # one\n    - b\n",
			ConfigurationPatch{Runtime: RuntimeConfigPatch{TrustServers: Set([]string{"a", "b"})}}},
		{"same flow list", "configuration:\n  pinnedServers: [ a,  b ] # p\n",
			ConfigurationPatch{Runtime: RuntimeConfigPatch{PinnedServers: Set([]string{"a", "b"})}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config.yaml")
			initial := []byte(tc.text)
			if err := os.WriteFile(path, initial, 0600); err != nil {
				t.Fatal(err)
			}
			past := time.Now().Add(-2 * time.Hour)
			if err := os.Chtimes(path, past, past); err != nil {
				t.Fatal(err)
			}
			before, err := os.Stat(path)
			if err != nil {
				t.Fatal(err)
			}
			paths, err := ResolvePaths(path)
			if err != nil {
				t.Fatal(err)
			}
			res, err := NewStore(paths).Apply(context.Background(), tc.patch)
			if err != nil {
				t.Fatal(err)
			}
			if res.Changed {
				t.Fatal("Changed=true for a patch that changes no byte")
			}
			after, err := os.Stat(path)
			if err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if string(data) != string(initial) || !after.ModTime().Equal(before.ModTime()) {
				t.Fatalf("file written: %q, mtime %s -> %s", data, before.ModTime(), after.ModTime())
			}
		})
	}
	t.Run("equal keys keep their bytes beside a changed one", func(t *testing.T) {
		mustSplice(t, "configuration:\n  scoreThreshold: 0.50 # s\n  trustServers:\n    - a  # one\n  logLevel: INFO\n",
			ConfigurationPatch{Runtime: RuntimeConfigPatch{
				ScoreThreshold: Set(0.5), TrustServers: Set([]string{"a"}), LogLevel: Set("DEBUG"),
			}},
			"configuration:\n  scoreThreshold: 0.50 # s\n  trustServers:\n    - a  # one\n  logLevel: DEBUG\n")
	})
}

// D1: the splice imports only the standard library and yaml.v3.
func TestSpliceImportsNoNewDependency(t *testing.T) {
	file, err := parser.ParseFile(token.NewFileSet(), "splice.go", nil, parser.ImportsOnly)
	if err != nil {
		t.Fatal(err)
	}
	for _, spec := range file.Imports {
		path, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			t.Fatal(err)
		}
		first, _, _ := strings.Cut(path, "/")
		if strings.Contains(first, ".") && path != "gopkg.in/yaml.v3" {
			t.Fatalf("splice.go imports %s; D1 allows the standard library and gopkg.in/yaml.v3 only", path)
		}
	}
}
