package config

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

// checkProviderURLs refuses a provider URL that carries a credential (0057 Phase 3, pass 7, rows W28-W38): a
// transport error quotes the URL it failed on. The error names each bad field and where the key belongs, and never
// shows any part of a URL. A value taken from the environment is named by its variable.
func checkProviderURLs(ie IntelligenceEngine) error {
	fields := []struct{ urlKey, keyKey, value string }{
		{"api_url", "api_key", ie.APIURL},
		{"thinking_api_url", "thinking_api_key", ie.ThinkingAPIURL},
		{"embedding_api_url", "embedding_api_key", ie.EmbeddingAPIURL},
	}
	var errs []error
	for _, f := range fields {
		found := providerURLCredential(f.value)
		if found == "" {
			continue
		}
		source := ""
		variable := "MAGIC_TOOLS_" + strings.ToUpper(strings.ReplaceAll(learningKeyPrefix+f.urlKey, ".", "_"))
		if env := os.Getenv(variable); env != "" && env == f.value {
			source = " (set by " + variable + ")"
		}
		format := "%s%s%s holds %s: move the key to %s%s and remove it from the URL"
		if found == atInPath {
			format = "%s%s%s has %s: write a path \"@\" as %%40; if it is part of a password, move the key to %s%s " +
				"and remove it from the URL"
		}
		errs = append(errs, fmt.Errorf(format, learningKeyPrefix, f.urlKey, source, found, learningKeyPrefix, f.keyKey))
	}
	return errors.Join(errs...)
}

// atInPath is what providerURLCredential finds in a URL that may hold no credential at all.
const atInPath = `an "@" in its path after a ":" such as a port's, refused because it reads like a password holding a "/"`

// providerURLCredential says what in raw may hold a credential, or "" for nothing. It reads the text rather than
// parsing it, so a URL that does not parse is judged too.
//
// Any query is refused, not a list of names: every consumer appends its path to the URL, so a base URL with a query
// never worked. A "@" after the authority counts when the authority holds a ":", which is how a password with a "/"
// or a "#" reads.
func providerURLCredential(raw string) string {
	const userinfo = `user information before an "@"`
	rest := strings.TrimSpace(raw)
	if strings.Contains(rest, "?") {
		return "a query string, which may carry a key"
	}
	if _, after, found := strings.Cut(rest, "://"); found {
		rest = after
	} else {
		rest = strings.TrimPrefix(rest, "//")
	}
	authority, tail := rest, ""
	if end := strings.IndexAny(rest, "/#"); end >= 0 {
		authority, tail = rest[:end], rest[end:]
	}
	switch {
	case strings.Contains(authority, "@"), strings.Contains(authority, "%40"):
		return userinfo
	case strings.Contains(authority, ":") && strings.Contains(tail, "@"):
		return atInPath
	}
	return ""
}
