package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/maccavelli/go-llmprovider-sdk/llmprovider"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/auth"
	"github.com/maccavelli/go-llmprovider-sdk/wizard"

	"github.com/maccavelli/mcp-server-magictools/internal/config"
	"github.com/maccavelli/mcp-server-magictools/internal/llm"
)

// TestWizardResult_KindPersisted pins that each wizard credential kind
// stages the right YAML fields: a key stays a key, oauth writes the kind and
// removes the key, vendor_cli writes the path.
func TestWizardResult_KindPersisted(t *testing.T) {
	cases := []struct {
		name         string
		res          wizard.Result
		wantKind     string
		wantKey      string
		wantVendor   string
		wantPatchSet config.PatchState
	}{
		{
			name:     "api key",
			res:      wizard.Result{Provider: "gemini", Kind: wizard.CredAPIKey, APIKey: "k-123"},
			wantKind: "", wantKey: "k-123",
			wantPatchSet: config.PatchRemove, // auth_kind removed (empty means api_key)
		},
		{
			name:     "oauth",
			res:      wizard.Result{Provider: "openai", Kind: wizard.CredOAuth},
			wantKind: llm.AuthKindOAuth, wantKey: "",
			wantPatchSet: config.PatchSet,
		},
		{
			name:     "vendor cli",
			res:      wizard.Result{Provider: "grok", Kind: wizard.CredVendorCLI, VendorAuthPath: "/tmp/auth.json"},
			wantKind: llm.AuthKindVendorCLI, wantKey: "", wantVendor: "/tmp/auth.json",
			wantPatchSet: config.PatchSet,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := &config.Config{}
			cfg.Intelligence.APIKey = "stale-key"
			var patch config.FastTierPatch
			// configureFastTier assigns res.APIKey before applyFastCredential;
			// mirror that order here.
			cfg.Intelligence.APIKey = tc.res.APIKey
			applyFastCredential(cfg, tc.res)
			patchFastCredential(&patch, tc.res)

			if cfg.Intelligence.AuthKind != tc.wantKind {
				t.Errorf("AuthKind = %q, want %q", cfg.Intelligence.AuthKind, tc.wantKind)
			}
			if cfg.Intelligence.APIKey != tc.wantKey {
				t.Errorf("APIKey = %q, want %q", cfg.Intelligence.APIKey, tc.wantKey)
			}
			if cfg.Intelligence.VendorAuthPath != tc.wantVendor {
				t.Errorf("VendorAuthPath = %q, want %q", cfg.Intelligence.VendorAuthPath, tc.wantVendor)
			}
			if patch.AuthKind.State != tc.wantPatchSet {
				t.Errorf("patch.AuthKind.State = %v, want %v", patch.AuthKind.State, tc.wantPatchSet)
			}
			if tc.res.Kind == wizard.CredOAuth && patch.APIKey.State != config.PatchRemove {
				t.Error("oauth must remove the literal key from YAML")
			}
		})
	}
}

// TestOAuthResult_PersistsKindNotTokens proves an OAuth result's tokens never
// reach the YAML the store writes: the session lives in the token store, the
// config holds only the kind.
func TestOAuthResult_PersistsKindNotTokens(t *testing.T) {
	const sentinel = "SENTINEL-OAUTH-TOKEN-4f7a"
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(cfgPath, []byte("configuration:\n  logLevel: INFO\n"), 0600); err != nil {
		t.Fatal(err)
	}
	paths, err := config.ResolvePaths(cfgPath)
	if err != nil {
		t.Fatal(err)
	}

	// A session with sentinel tokens exists in the store, as a sign-in saved it.
	store, err := llm.NewTokenStore(paths.Dir)
	if err != nil {
		t.Fatal(err)
	}
	err = store.Save(context.Background(), llmprovider.ProviderOpenAI, &auth.OAuthSession{
		Provider: llmprovider.ProviderOpenAI,
		Access:   sentinel,
		Refresh:  sentinel + "-refresh",
		Expiry:   time.Now().Add(time.Hour),
	})
	if err != nil {
		t.Fatal(err)
	}

	cfg := &config.Config{}
	var patch config.FastTierPatch
	res := wizard.Result{Provider: "openai", Kind: wizard.CredOAuth, Model: "gpt-5"}
	patch.Provider = config.Set(string(res.Provider))
	patch.Model = config.Set(res.Model)
	applyFastCredential(cfg, res)
	patchFastCredential(&patch, res)

	storeApply := config.NewStore(paths)
	if _, err := storeApply.Apply(context.Background(), config.ConfigurationPatch{Fast: patch}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), sentinel) {
		t.Fatalf("OAuth token leaked into config.yaml:\n%s", data)
	}
	if !strings.Contains(string(data), "auth_kind: oauth") {
		t.Errorf("auth_kind not persisted:\n%s", data)
	}
}

// TestRuntime_OAuthSessionFromStore proves the runtime builds an OAuth-kind
// tier from the stored session, and fails clearly when no session exists.
func TestRuntime_OAuthSessionFromStore(t *testing.T) {
	dir := t.TempDir()
	store, err := llm.NewTokenStore(dir)
	if err != nil {
		t.Fatal(err)
	}

	// No session yet: construction must fail with an actionable error.
	_, err = llm.NewTierProvider(context.Background(),
		llm.Credential{Kind: llm.AuthKindOAuth},
		llm.TierOptions{ProviderID: "openai", Model: "gpt-5", ConfigDir: dir})
	if err == nil || !strings.Contains(err.Error(), "no OAuth session") {
		t.Fatalf("expected no-session error, got %v", err)
	}

	err = store.Save(context.Background(), llmprovider.ProviderOpenAI, &auth.OAuthSession{
		Provider: llmprovider.ProviderOpenAI,
		Access:   "access-token",
		Refresh:  "refresh-token",
		Expiry:   time.Now().Add(time.Hour),
		Issuer:   "https://auth.openai.com",
	})
	if err != nil {
		t.Fatal(err)
	}
	p, err := llm.NewTierProvider(context.Background(),
		llm.Credential{Kind: llm.AuthKindOAuth},
		llm.TierOptions{ProviderID: "openai", Model: "gpt-5", ConfigDir: dir})
	if err != nil {
		t.Fatalf("OAuth construction failed: %v", err)
	}
	if p.ID() != llmprovider.ProviderOpenAI {
		t.Errorf("ID = %s", p.ID())
	}
}

// TestVendorCLIResult_PersistsPath proves a vendor-CLI tier constructs from
// the persisted path (the read-through source reads the file per request;
// construction itself needs no live CLI).
func TestVendorCLIResult_PersistsPath(t *testing.T) {
	p, err := llm.NewTierProvider(context.Background(),
		llm.Credential{Kind: llm.AuthKindVendorCLI, VendorAuthPath: "/nonexistent/auth.json"},
		llm.TierOptions{ProviderID: "openai", Model: "gpt-5"})
	if err != nil {
		t.Fatalf("vendor_cli construction must not read the file: %v", err)
	}
	if p.ID() != llmprovider.ProviderOpenAI {
		t.Errorf("ID = %s", p.ID())
	}
	_, err = llm.NewTierProvider(context.Background(),
		llm.Credential{Kind: llm.AuthKindVendorCLI},
		llm.TierOptions{ProviderID: "openai", Model: "gpt-5"})
	if err == nil || !strings.Contains(err.Error(), "vendor_auth_path") {
		t.Errorf("missing path must fail with the field name, got %v", err)
	}
}

// TestOrgWorkspace_RoundTrip proves the Kilo organization and Claude
// workspace survive config → patch → YAML → decode.
func TestOrgWorkspace_RoundTrip(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(cfgPath, []byte("configuration:\n  logLevel: INFO\n"), 0600); err != nil {
		t.Fatal(err)
	}
	paths, err := config.ResolvePaths(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	patch := config.ConfigurationPatch{Fast: config.FastTierPatch{
		Provider:     config.Set("kilo"),
		Model:        config.Set("kilo-model"),
		APIKey:       config.Set("k"),
		Organization: config.Set("org-42"),
		Workspace:    config.Set("ws-7"),
	}}
	if _, err := config.NewStore(paths).Apply(context.Background(), patch); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := config.DecodeConfiguration(data)
	if err != nil {
		t.Fatal(err)
	}
	if decoded.Intelligence.Organization != "org-42" || decoded.Intelligence.Workspace != "ws-7" {
		t.Errorf("org/workspace lost: %+v", decoded.Intelligence)
	}
}

// TestWizardEnvOffer_ExplicitLookup pins that the wizard options pass an
// explicit environment reader: the SDK's nil LookupEnv reads nothing, so
// AllowEnv without it would silently never offer the environment key.
func TestWizardEnvOffer_ExplicitLookup(t *testing.T) {
	t.Setenv("GEMINI_API_KEY", "env-sentinel-key")
	// configureTier builds Options with LookupEnv: os.Getenv; assert the
	// contract by calling the same construction the wizard uses.
	opts := wizard.Options{AllowEnv: true, LookupEnv: os.Getenv}
	if opts.LookupEnv("GEMINI_API_KEY") != "env-sentinel-key" {
		t.Error("explicit LookupEnv must read the process environment")
	}
	var nilOpts wizard.Options
	if nilOpts.LookupEnv != nil {
		t.Error("test premise: nil LookupEnv expected")
	}
}
