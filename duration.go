package envguard

import (
	"fmt"
	"time"
)

func validateDurationDefinition(rule Rule) error {
	if rule.MinDuration == "" && rule.MaxDuration == "" {
		return nil
	}
	if rule.Type != "duration" {
		return fmt.Errorf("minDuration and maxDuration require duration type")
	}
	minimum, err := parseOptionalDuration(rule.MinDuration)
	if err != nil {
		return fmt.Errorf("invalid minDuration: %w", err)
	}
	maximum, err := parseOptionalDuration(rule.MaxDuration)
	if err != nil {
		return fmt.Errorf("invalid maxDuration: %w", err)
	}
	if minimum != nil && maximum != nil && *minimum > *maximum {
		return fmt.Errorf("minDuration %s exceeds maxDuration %s", rule.MinDuration, rule.MaxDuration)
	}
	return nil
}

func parseOptionalDuration(value string) (*time.Duration, error) {
	if value == "" {
		return nil, nil
	}
	parsed, err := time.ParseDuration(value)
	if err != nil {
		return nil, err
	}
	return &parsed, nil
}

func validateDurationValue(rule Rule, value string) string {
	parsed, err := time.ParseDuration(value)
	if err != nil {
		return "must be a valid Go duration such as 30s or 250ms"
	}
	if minimum, _ := parseOptionalDuration(rule.MinDuration); minimum != nil && parsed < *minimum {
		return fmt.Sprintf("must be at least %s", rule.MinDuration)
	}
	if maximum, _ := parseOptionalDuration(rule.MaxDuration); maximum != nil && parsed > *maximum {
		return fmt.Sprintf("must be at most %s", rule.MaxDuration)
	}
	return ""
}
