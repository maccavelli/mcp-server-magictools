package config

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"os"

	"github.com/spf13/viper"
	"gopkg.in/yaml.v3"
)

// ApplyResult contains auditing and activation metadata after a transaction.
type ApplyResult struct {
	Changed         bool
	ChangedPaths    []string
	OldHash         string
	NewHash         string
	RestartRequired bool
}

// ConfigStore handles locked, atomic, selective configuration AST mutations.
type ConfigStore struct {
	Paths Paths
}

// NewStore creates a ConfigStore instance bound to resolved paths.
func NewStore(paths Paths) *ConfigStore {
	return &ConfigStore{Paths: paths}
}

// Apply executes an atomic, locked, selective patch transaction against the config file.
func (s *ConfigStore) Apply(ctx context.Context, patch ConfigurationPatch) (ApplyResult, error) {
	if s == nil || s.Paths.Config == "" {
		return ApplyResult{}, fmt.Errorf("invalid config store target")
	}

	lockPath := s.Paths.Config + ".lock"
	fl, err := lockFile(lockPath)
	if err != nil {
		return ApplyResult{}, fmt.Errorf("acquire config lock failed: %w", err)
	}
	defer func() {
		if fl != nil {
			_ = fl.unlock() //nolint:errcheck // best-effort lock release
		}
	}()

	existingData, err := os.ReadFile(s.Paths.Config)
	if err != nil {
		return ApplyResult{}, fmt.Errorf("read existing config failed: %w", err)
	}

	oldHashHex := fmt.Sprintf("%x", sha256.Sum256(existingData))

	var doc yaml.Node
	if err := yaml.Unmarshal(existingData, &doc); err != nil {
		return ApplyResult{}, fmt.Errorf("parse existing YAML failed: %w", err)
	}

	if doc.Kind != yaml.DocumentNode || len(doc.Content) == 0 || doc.Content[0].Kind != yaml.MappingNode {
		return ApplyResult{}, fmt.Errorf("existing config is not a valid YAML mapping")
	}

	if patch.IsEmpty() {
		return ApplyResult{
			Changed: false,
			OldHash: oldHashHex,
			NewHash: oldHashHex,
		}, nil
	}

	// 0058: the changed values are spliced into the original bytes; every other byte is kept (S1-S8, N1-N12).
	plan := planPatch(patch)
	newData, err := spliceConfig(existingData, &doc, plan)
	if err != nil {
		return ApplyResult{}, fmt.Errorf("splice candidate YAML failed: %w", err)
	}

	newHashHex := fmt.Sprintf("%x", sha256.Sum256(newData))

	if bytes.Equal(newData, existingData) {
		// 0058 N17: S9 runs before the no-change exit too, so a key a merge (<<) supplies is refused, not reported
		// unchanged while it keeps taking effect.
		if err := checkSplicedValues(existingData, newData, plan); err != nil {
			return ApplyResult{}, fmt.Errorf("check candidate failed: %w", err)
		}
		return ApplyResult{
			Changed: false,
			OldHash: oldHashHex,
			NewHash: newHashHex,
		}, nil
	}

	// Validate candidate using pure DecodeConfiguration
	if _, err := DecodeConfiguration(newData); err != nil {
		return ApplyResult{}, fmt.Errorf("validate candidate failed: %w", err)
	}

	// 0058 S9: the candidate must decode to the original's values with the patch applied, types included.
	if err := checkSplicedValues(existingData, newData, plan); err != nil {
		return ApplyResult{}, fmt.Errorf("check candidate failed: %w", err)
	}
	changedPaths := plan.changedPaths()

	// Atomic write
	if err := atomicWriteFile(s.Paths.Config, newData); err != nil {
		return ApplyResult{}, fmt.Errorf("commit config atomically failed: %w", err)
	}

	return ApplyResult{
		Changed:         true,
		ChangedPaths:    changedPaths,
		OldHash:         oldHashHex,
		NewHash:         newHashHex,
		RestartRequired: true,
	}, nil
}

// DecodeConfiguration is a pure configuration decoder that unmarshals and validates
// candidate YAML bytes without side effects (no file generation or IDE migration).
func DecodeConfiguration(data []byte) (*Config, error) {
	v := viper.New()
	v.SetConfigType("yaml")
	if err := v.ReadConfig(bytes.NewReader(data)); err != nil {
		return nil, fmt.Errorf("invalid YAML syntax: %w", err)
	}

	tokenSetting, tokenErr := maxResponseTokensFromViper(v)
	if tokenErr != nil {
		return nil, tokenErr
	}

	var ide IDEConfig
	if err := v.Unmarshal(&ide); err != nil {
		return nil, fmt.Errorf("failed to unmarshal candidate configuration: %w", err)
	}

	if err := checkProviderURLs(ide.Configuration.Intelligence); err != nil {
		return nil, err
	}

	cfg := &Config{
		LogFormat:    ide.Configuration.LogFormat,
		LogLevel:     ide.Configuration.LogLevel,
		MCPLogLevel:  ide.Configuration.MCPLogLevel,
		Intelligence: ide.Configuration.Intelligence,
	}
	if err := applyResolvedMaxResponseTokens(cfg, tokenSetting); err != nil {
		return nil, err
	}

	return cfg, nil
}
