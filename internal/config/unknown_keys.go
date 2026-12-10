package config

import (
	"encoding/json"
	"log/slog"
	"reflect"
	"sort"
	"strings"
	"sync"

	"github.com/go-viper/mapstructure/v2"
	"github.com/spf13/viper"
)

const (
	unknownSourceConfigYAML = "config.yaml"
	unknownSourceIDEOverlay = "ide_overlay"
)

// UnknownKey is one key the latest successful load did not recognise.
// Source is config.yaml or ide_overlay.
type UnknownKey struct {
	Key    string `json:"key"`
	Source string `json:"source"`
}

var (
	unknownMu          sync.Mutex
	unknownWarned      = map[string]struct{}{}
	latestUnknownKeys  = []UnknownKey{}
	configurationNames = sync.OnceValue(configurationBlockJSONNames)
)

// LatestUnknownKeys returns a copy of the unknown keys from the latest
// successful load. The slice is empty when that load had none.
func LatestUnknownKeys() []UnknownKey {
	unknownMu.Lock()
	defer unknownMu.Unlock()
	out := make([]UnknownKey, len(latestUnknownKeys))
	copy(out, latestUnknownKeys)
	return out
}

func decodeIDEConfig(v *viper.Viper, ide *IDEConfig) ([]string, error) {
	var meta mapstructure.Metadata
	if err := v.Unmarshal(ide, func(dc *mapstructure.DecoderConfig) {
		dc.Metadata = &meta
	}); err != nil {
		return nil, err
	}
	unused := append([]string(nil), meta.Unused...)
	sort.Strings(unused)
	return unused, nil
}

func unknownOverlayConfigurationKeys(data []byte) []string {
	var root map[string]json.RawMessage
	if err := json.Unmarshal(data, &root); err != nil {
		return nil
	}
	raw, ok := root["configuration"]
	if !ok || len(raw) == 0 || string(raw) == "null" {
		return nil
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		return nil
	}
	var unknown []string
	for key := range fields {
		if !knownConfigurationKey(key) {
			unknown = append(unknown, key)
		}
	}
	sort.Strings(unknown)
	return unknown
}

func knownConfigurationKey(key string) bool {
	for _, name := range configurationNames() {
		if strings.EqualFold(name, key) {
			return true
		}
	}
	return false
}

func configurationBlockJSONNames() []string {
	block := reflect.TypeOf(ConfigurationBlock{})
	names := make([]string, 0, block.NumField())
	for i := 0; i < block.NumField(); i++ {
		field := block.Field(i)
		tag := field.Tag.Get("json")
		if tag == "-" {
			continue
		}
		name := field.Name
		if tag != "" {
			name, _, _ = strings.Cut(tag, ",")
			if name == "" || name == "-" {
				continue
			}
		}
		names = append(names, name)
	}
	return names
}

func publishUnknownKeys(configPath string, unused, overlay []string) {
	var found []UnknownKey
	if !strings.HasSuffix(strings.ToLower(configPath), ".json") {
		for _, key := range unused {
			found = append(found, UnknownKey{Key: key, Source: unknownSourceConfigYAML})
		}
	}
	for _, key := range overlay {
		found = append(found, UnknownKey{Key: key, Source: unknownSourceIDEOverlay})
	}
	noteUnknownKeys(found)
}

func noteUnknownKeys(found []UnknownKey) {
	sort.Slice(found, func(i, j int) bool {
		if found[i].Source != found[j].Source {
			return found[i].Source < found[j].Source
		}
		return found[i].Key < found[j].Key
	})
	deduped := make([]UnknownKey, 0, len(found))
	for _, item := range found {
		if n := len(deduped); n > 0 && deduped[n-1] == item {
			continue
		}
		deduped = append(deduped, item)
	}

	unknownMu.Lock()
	defer unknownMu.Unlock()
	latestUnknownKeys = deduped
	for _, item := range deduped {
		id := item.Source + "\x00" + item.Key
		if _, seen := unknownWarned[id]; seen {
			continue
		}
		unknownWarned[id] = struct{}{}
		slog.Warn("config: unknown key", "key", item.Key, "source", item.Source)
	}
}
