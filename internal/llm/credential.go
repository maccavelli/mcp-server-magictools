package llm

import (
	"context"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/maccavelli/go-llmprovider-sdk/llmprovider"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/auth"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/providers"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/providers/claude"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/providers/kilo"
)

// Credential kinds persisted in config (MADR 0019). Empty means api_key so
// every pre-0019 config loads unchanged.
const (
	AuthKindAPIKey    = "api_key"
	AuthKindOAuth     = "oauth"
	AuthKindVendorCLI = "vendor_cli"
)

// TokenStoreDir is the owner-only directory holding OAuth sessions, beside
// the resolved config file. Tokens never enter config.yaml.
func TokenStoreDir(configDir string) string {
	return filepath.Join(configDir, "tokens")
}

// NewTokenStore opens the file-backed OAuth session store under configDir.
func NewTokenStore(configDir string) (*auth.FileTokenStore, error) {
	return auth.NewFileTokenStore(TokenStoreDir(configDir))
}

// Credential carries what one tier's config says about its credential.
type Credential struct {
	Kind           string // "", api_key, oauth, vendor_cli
	APIKey         string
	VendorAuthPath string
}

// TierOptions carries the per-tier construction inputs beyond the credential.
type TierOptions struct {
	ProviderID   string
	Model        string
	BaseURL      string
	Organization string // Kilo organization, when chosen
	Workspace    string // Claude workspace, when chosen
	ConfigDir    string // resolved config dir; OAuth sessions live under it
	HTTPClient   *http.Client
}

// NewTierProvider builds one tier's provider from its persisted credential
// kind: a static key, an OAuth session loaded from the token store, or a
// vendor-CLI read-through. It is the runtime counterpart of the wizard's
// Result persistence (MADR 0019 decision part 4).
func NewTierProvider(ctx context.Context, cred Credential, t TierOptions) (Provider, error) {
	opts := tierOpts(t.HTTPClient, t.BaseURL)
	if t.ProviderID == string(llmprovider.ProviderKilo) && strings.TrimSpace(t.Organization) != "" {
		opts = append(opts, kilo.WithOrganization(strings.TrimSpace(t.Organization)))
	}
	if t.ProviderID == string(llmprovider.ProviderClaude) && strings.TrimSpace(t.Workspace) != "" {
		opts = append(opts, claude.WithWorkspace(strings.TrimSpace(t.Workspace)))
	}

	switch cred.Kind {
	case "", AuthKindAPIKey:
		return NewProvider(t.ProviderID, cred.APIKey, t.Model, opts...)
	case AuthKindOAuth:
		if t.ConfigDir == "" {
			return nil, fmt.Errorf("llm: oauth tier %q needs the resolved config dir for its token store", t.ProviderID)
		}
		store, err := NewTokenStore(t.ConfigDir)
		if err != nil {
			return nil, fmt.Errorf("llm: open token store: %w", err)
		}
		id := llmprovider.ProviderID(t.ProviderID)
		session, err := store.Load(ctx, id)
		if err != nil {
			return nil, fmt.Errorf("llm: load OAuth session for %q: %w", t.ProviderID, err)
		}
		if session == nil {
			return nil, fmt.Errorf("llm: no OAuth session for %q; run configure to sign in", t.ProviderID)
		}
		session.UseStore(store)
		all := append([]llmprovider.Option{
			llmprovider.WithTokenSource(session),
			llmprovider.WithModel(t.Model),
			llmprovider.WithMaxTokens(defaultMaxTokens),
		}, opts...)
		return providers.New(id, all...)
	case AuthKindVendorCLI:
		if cred.VendorAuthPath == "" {
			return nil, fmt.Errorf("llm: vendor_cli tier %q has no vendor_auth_path", t.ProviderID)
		}
		source := &auth.VendorCLISession{Provider: llmprovider.ProviderID(t.ProviderID), Path: cred.VendorAuthPath}
		all := append([]llmprovider.Option{
			llmprovider.WithTokenSource(source),
			llmprovider.WithModel(t.Model),
			llmprovider.WithMaxTokens(defaultMaxTokens),
		}, opts...)
		return providers.New(llmprovider.ProviderID(t.ProviderID), all...)
	default:
		return nil, fmt.Errorf("llm: unknown auth_kind %q for %q", cred.Kind, t.ProviderID)
	}
}
