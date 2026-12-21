package envguard

import (
	"fmt"
	"net/url"
	"slices"
	"strings"
)

func validateURLDefinition(rule Rule) error {
	if len(rule.Schemes) == 0 {
		return nil
	}
	if rule.Type != "url" {
		return fmt.Errorf("schemes require url type")
	}
	seen := make(map[string]struct{}, len(rule.Schemes))
	for _, scheme := range rule.Schemes {
		if scheme == "" || scheme != strings.ToLower(scheme) {
			return fmt.Errorf("URL schemes must be non-empty lowercase strings")
		}
		if _, exists := seen[scheme]; exists {
			return fmt.Errorf("URL scheme %q is duplicated", scheme)
		}
		seen[scheme] = struct{}{}
	}
	return nil
}

func validateURLValue(rule Rule, value string) string {
	parsed, err := url.Parse(value)
	if err != nil || !parsed.IsAbs() || parsed.Host == "" {
		return "must be an absolute URL with a host"
	}
	if len(rule.Schemes) > 0 && !slices.Contains(rule.Schemes, parsed.Scheme) {
		return "must use one of these URL schemes: " + strings.Join(rule.Schemes, ", ")
	}
	return ""
}
