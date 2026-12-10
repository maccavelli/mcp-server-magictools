package config

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/spf13/viper"
)

const (
	maxResponseTokensDefault = 5000
	maxResponseTokensCap     = 6000
	maxResponseTokensKey     = "configuration.maxResponseTokens"
)

func maxResponseTokensInvalid(got string) error {
	return fmt.Errorf("maxResponseTokens must be an integer from 0 to 6000 (6000-token / 24,000-byte cap), got %s", got)
}

// ResolveMaxResponseTokens maps the optional setting onto the applied budget.
// A nil pointer is the default of 5000 tokens. Zero turns optimisation off.
// Integers from 1 to 6000 are the inline budget. Any other integer is rejected
// with an error that names the key and the 6000-token / 24,000-byte cap.
func ResolveMaxResponseTokens(v *int) (int, error) {
	if v == nil {
		return maxResponseTokensDefault, nil
	}
	if *v < 0 || *v > maxResponseTokensCap {
		return 0, maxResponseTokensInvalid(strconv.Itoa(*v))
	}
	return *v, nil
}

func applyResolvedMaxResponseTokens(cfg *Config, v *int) error {
	n, err := ResolveMaxResponseTokens(v)
	if err != nil {
		return err
	}
	cfg.MaxResponseTokens = n
	// Zero is the only resolved value that means off. An absent key resolves
	// to the default, so this does not treat "unset" as off.
	cfg.NoOptimize = n == 0
	return nil
}

func maxResponseTokensFromViper(v *viper.Viper) (*int, error) {
	if v == nil || !v.InConfig(maxResponseTokensKey) {
		return nil, nil
	}
	return maxResponseTokensFromRaw(v.Get(maxResponseTokensKey))
}

func maxResponseTokensFromRaw(raw any) (*int, error) {
	switch n := raw.(type) {
	case int:
		return &n, nil
	case int64:
		if n > math.MaxInt || n < math.MinInt {
			return nil, maxResponseTokensInvalid(strconv.FormatInt(n, 10))
		}
		v := int(n)
		return &v, nil
	case uint64:
		if n > uint64(math.MaxInt) {
			return nil, maxResponseTokensInvalid(strconv.FormatUint(n, 10))
		}
		v := int(n)
		return &v, nil
	case float64:
		if math.IsNaN(n) || math.IsInf(n, 0) || n != math.Trunc(n) {
			return nil, maxResponseTokensInvalid(strconv.FormatFloat(n, 'f', -1, 64))
		}
		if n > float64(math.MaxInt) || n < float64(math.MinInt) {
			return nil, maxResponseTokensInvalid(strconv.FormatFloat(n, 'f', -1, 64))
		}
		v := int(n)
		return &v, nil
	case json.Number:
		return maxResponseTokensFromRaw(n.String())
	case string:
		v, err := strconv.Atoi(strings.TrimSpace(n))
		if err != nil {
			return nil, maxResponseTokensInvalid(n)
		}
		return &v, nil
	default:
		return nil, maxResponseTokensInvalid(fmt.Sprint(raw))
	}
}

func parseMaxResponseTokensString(raw string) (*int, error) {
	raw = strings.TrimSpace(raw)
	n, err := strconv.Atoi(raw)
	if err != nil {
		return nil, maxResponseTokensInvalid(raw)
	}
	return &n, nil
}

// jsonMaxResponseTokens reads the optional key from an IDE JSON document.
// present is false when the key is absent. An invalid value is an error even
// though encoding/json would otherwise ignore or reject the whole document.
func jsonDecoded(data []byte, dest any) bool {
	return json.Unmarshal(data, dest) == nil
}

func jsonMaxResponseTokens(data []byte) (value *int, present bool, err error) {
	var root struct {
		Configuration json.RawMessage `json:"configuration"`
	}
	if !jsonDecoded(data, &root) || len(root.Configuration) == 0 {
		return nil, false, nil
	}
	var fields map[string]json.RawMessage
	if !jsonDecoded(root.Configuration, &fields) {
		return nil, false, nil
	}
	raw, ok := fields["maxResponseTokens"]
	if !ok || string(raw) == "null" {
		return nil, false, nil
	}
	dec := json.NewDecoder(strings.NewReader(string(raw)))
	dec.UseNumber()
	var parsed any
	if err := dec.Decode(&parsed); err != nil || parsed == nil {
		return nil, true, maxResponseTokensInvalid(string(raw))
	}
	value, err = maxResponseTokensFromRaw(parsed)
	if err != nil {
		return nil, true, err
	}
	return value, true, nil
}
