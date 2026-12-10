package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/maccavelli/go-llmprovider-sdk/wizard"
)

// Credential sessions drive runConfigure through the menu prompter and one
// store.Apply on Save and Exit. configureLLM returns the wizard.Result the
// tier handler persists. The SDK wizard itself is not scripted: configureTier
// calls it on ptermPrompter with a live model listing, which the menu prompter
// never sees and which refuses a fake key.
//
// Tiers at HEAD. Fast and thinking offer a literal key for every generative
// provider, oauth for OpenAI, Grok, and Kilo's device sign-in, and vendor-cli
// for OpenAI and Grok. Embedding offers a literal key only (promptTierAPIKey);
// it has no auth kind and no vendor path. Its provider menu is
// pterm.DefaultInteractiveSelect, not the menu prompter, and the embedding
// step can still store a resolved environment secret until 0002. These tests
// cover fast and thinking, the tiers that offer the kind.

const credentialSessionYAML = "" +
	"configuration:\n" +
	"  intelligence:\n" +
	"    provider: openai\n" +
	"    model: gpt-old\n" +
	"    api_key: stale-fast-key\n" +
	"    auth_kind: vendor_cli\n" +
	"    vendor_auth_path: /tmp/stale-fast-vendor.json\n" +
	"    thinking_provider: grok\n" +
	"    thinking_model: grok-old\n" +
	"    thinking_api_key: stale-think-key\n" +
	"    thinking_auth_kind: vendor_cli\n" +
	"    thinking_vendor_auth_path: /tmp/stale-think-vendor.json\n"

type scriptedWizard struct {
	t     *testing.T
	calls []wizard.Result
	n     int
}

func (q *scriptedWizard) run(context.Context, wizard.Prompter, wizard.Options) (wizard.Result, error) {
	q.t.Helper()
	if q.n >= len(q.calls) {
		q.t.Fatalf("unexpected configureLLM call %d", q.n+1)
	}
	res := q.calls[q.n]
	q.n++
	return res, nil
}

func runCredentialSession(t *testing.T, results []wizard.Result) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(path, []byte(credentialSessionYAML), 0o600); err != nil {
		t.Fatal(err)
	}
	configureGlobals(t, path)
	wizardRun := &scriptedWizard{t: t, calls: results}
	prev := configureLLM
	configureLLM = wizardRun.run
	t.Cleanup(func() { configureLLM = prev })
	prompter := &scriptedPrompter{
		t: t,
		steps: []promptStep{
			{kind: promptSelect, match: "1) Fast"},
			{kind: promptSelect, match: "2) Thinking"},
			{kind: promptConfirm, yes: true},
			{kind: promptSelect, match: "6) Save"},
		},
	}
	installWizardSeam(t, prompter, nil)
	if err := runConfigure(configureCmd, nil); err != nil {
		t.Fatal(err)
	}
	if wizardRun.n != len(results) {
		t.Fatalf("configureLLM calls = %d, want %d", wizardRun.n, len(results))
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func yamlField(text, key string) (string, bool) {
	prefix := key + ":"
	for _, line := range strings.Split(text, "\n") {
		trim := strings.TrimSpace(line)
		if strings.HasPrefix(trim, prefix) {
			return strings.Trim(strings.TrimSpace(trim[len(prefix):]), `"`), true
		}
	}
	return "", false
}

func requireField(t *testing.T, text, key, want string) {
	t.Helper()
	got, ok := yamlField(text, key)
	if !ok || got != want {
		t.Fatalf("%s = %q (present %v), want %q\n%s", key, got, ok, want, text)
	}
}

func requireAbsent(t *testing.T, text, key string) {
	t.Helper()
	if _, ok := yamlField(text, key); ok {
		t.Fatalf("%s still on disk:\n%s", key, text)
	}
}

func requireNoSentinel(t *testing.T, text, sentinel string) {
	t.Helper()
	if strings.Contains(text, sentinel) {
		t.Fatalf("config.yaml contains %s:\n%s", sentinel, text)
	}
}

// TestLiteralCredentialPersistsKey pins K2. Fast (Gemini, key only) and
// thinking (Claude, key only) each keep the literal the wizard returned,
// replacing the stale key.
func TestLiteralCredentialPersistsKey(t *testing.T) {
	const fastKey = "literal-fast-k2"
	const thinkKey = "literal-think-k2"
	text := runCredentialSession(t, []wizard.Result{
		{Provider: "gemini", Model: "gemini-flash", Kind: wizard.CredAPIKey, APIKey: fastKey},
		{Provider: "claude", Model: "claude-sonnet", Kind: wizard.CredAPIKey, APIKey: thinkKey},
	})
	requireField(t, text, "api_key", fastKey)
	requireField(t, text, "thinking_api_key", thinkKey)
	requireAbsent(t, text, "auth_kind")
	requireAbsent(t, text, "vendor_auth_path")
	requireAbsent(t, text, "thinking_auth_kind")
	requireAbsent(t, text, "thinking_vendor_auth_path")
}

// TestOAuthPersistsNoSecret pins K3. Fast (OpenAI) and thinking (Grok) persist
// the oauth kind and drop the literal key, the vendor path, and a sentinel
// placed where a token could be copied onto the result.
func TestOAuthPersistsNoSecret(t *testing.T) {
	const sentinel = "SENTINEL-OAUTH-TOKEN-k3"
	text := runCredentialSession(t, []wizard.Result{
		{Provider: "openai", Model: "gpt-5", Kind: wizard.CredOAuth, APIKey: sentinel, VendorAuthPath: sentinel},
		{Provider: "grok", Model: "grok-4", Kind: wizard.CredOAuth, APIKey: sentinel, VendorAuthPath: sentinel},
	})
	requireNoSentinel(t, text, sentinel)
	requireField(t, text, "auth_kind", "oauth")
	requireField(t, text, "thinking_auth_kind", "oauth")
	requireAbsent(t, text, "api_key")
	requireAbsent(t, text, "thinking_api_key")
	requireAbsent(t, text, "vendor_auth_path")
	requireAbsent(t, text, "thinking_vendor_auth_path")
}

// TestVendorCLIPersistsPathOnly pins K4. Fast (OpenAI) and thinking (Grok)
// persist the vendor path and drop the literal key. The sentinel stands in
// for CLI output or auth-file contents carried on the result.
func TestVendorCLIPersistsPathOnly(t *testing.T) {
	const sentinel = "SENTINEL-VENDOR-FILE-k4"
	const fastPath = "/tmp/codex-auth.json"
	const thinkPath = "/tmp/grok-auth.json"
	text := runCredentialSession(t, []wizard.Result{
		{Provider: "openai", Model: "gpt-5", Kind: wizard.CredVendorCLI, APIKey: sentinel, VendorAuthPath: fastPath},
		{Provider: "grok", Model: "grok-4", Kind: wizard.CredVendorCLI, APIKey: sentinel, VendorAuthPath: thinkPath},
	})
	requireNoSentinel(t, text, sentinel)
	requireField(t, text, "vendor_auth_path", fastPath)
	requireField(t, text, "thinking_vendor_auth_path", thinkPath)
	requireField(t, text, "auth_kind", "vendor_cli")
	requireField(t, text, "thinking_auth_kind", "vendor_cli")
	requireAbsent(t, text, "api_key")
	requireAbsent(t, text, "thinking_api_key")
}

// TestCredentialClearSwitchRemovesOtherKind pins K5. Fast switches from a
// vendor path plus a literal key to oauth, which removes both. Thinking
// switches from those same fields to a literal key, which removes the vendor
// kind. One Save and Exit writes both.
func TestCredentialClearSwitchRemovesOtherKind(t *testing.T) {
	const oldFast = "stale-fast-key"
	const oldThink = "stale-think-key"
	const oldFastPath = "/tmp/stale-fast-vendor.json"
	const oldThinkPath = "/tmp/stale-think-vendor.json"
	const oauthSentinel = "SENTINEL-OAUTH-LEAK-k5"
	const newThinkKey = "literal-think-k5"
	text := runCredentialSession(t, []wizard.Result{
		{Provider: "openai", Model: "gpt-5", Kind: wizard.CredOAuth, APIKey: oauthSentinel, VendorAuthPath: oauthSentinel},
		{Provider: "grok", Model: "grok-4", Kind: wizard.CredAPIKey, APIKey: newThinkKey},
	})
	requireNoSentinel(t, text, oauthSentinel)
	requireNoSentinel(t, text, oldFast)
	requireNoSentinel(t, text, oldThink)
	requireNoSentinel(t, text, oldFastPath)
	requireNoSentinel(t, text, oldThinkPath)
	requireField(t, text, "auth_kind", "oauth")
	requireAbsent(t, text, "api_key")
	requireAbsent(t, text, "vendor_auth_path")
	requireField(t, text, "thinking_api_key", newThinkKey)
	requireAbsent(t, text, "thinking_auth_kind")
	requireAbsent(t, text, "thinking_vendor_auth_path")
}
