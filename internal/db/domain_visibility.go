package db

import (
	"slices"
	"strings"
)

const (
	serverBrainstorm   = "brainstorm"
	serverGoModernizer = "go-modernizer"
)

// IsServerVisibleInDomain reports whether tools from server are eligible for retrieval
// in the given search domain. Every server is visible in every domain: brainstorm and
// go-modernizer were masked in DomainUserLand only for the removed pipeline (0056 D40),
// and the pipeline's own domain is gone (0056 D14).
func IsServerVisibleInDomain(server, query, serverConstraint string, domain SearchDomain) bool {
	return true
}

// matchesNegativeTriggers reports whether every token of any negative trigger appears
// as a whole word in the query (same semantics as applyLexicalBoosts penalty).
func matchesNegativeTriggers(query string, triggers []string) bool {
	if len(triggers) == 0 {
		return false
	}
	queryLower := strings.ToLower(query)
	queryTokens := strings.Fields(queryLower)
	for _, neg := range triggers {
		negTokens := strings.Fields(strings.ToLower(neg))
		if len(negTokens) == 0 {
			continue
		}
		allMatch := true
		for _, nt := range negTokens {
			found := slices.Contains(queryTokens, nt)
			if !found {
				allMatch = false
				break
			}
		}
		if allMatch {
			return true
		}
	}
	return false
}
