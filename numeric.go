package envguard

import "fmt"

func validateNumericDefinition(rule Rule) error {
	if rule.Minimum == nil && rule.Maximum == nil {
		return nil
	}
	if rule.Type != "integer" {
		return fmt.Errorf("minimum and maximum require integer type")
	}
	if rule.Minimum != nil && rule.Maximum != nil && *rule.Minimum > *rule.Maximum {
		return fmt.Errorf("minimum %d exceeds maximum %d", *rule.Minimum, *rule.Maximum)
	}
	return nil
}

func validateNumericRange(rule Rule, value int64) string {
	if rule.Minimum != nil && value < *rule.Minimum {
		return fmt.Sprintf("must be at least %d", *rule.Minimum)
	}
	if rule.Maximum != nil && value > *rule.Maximum {
		return fmt.Sprintf("must be at most %d", *rule.Maximum)
	}
	return ""
}
