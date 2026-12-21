package envguard

import (
	"fmt"
	"unicode/utf8"
)

func validateLengthDefinition(minimum, maximum *int) error {
	if minimum != nil && *minimum < 0 {
		return fmt.Errorf("minLength must be zero or greater")
	}
	if maximum != nil && *maximum < 0 {
		return fmt.Errorf("maxLength must be zero or greater")
	}
	if minimum != nil && maximum != nil && *minimum > *maximum {
		return fmt.Errorf("minLength %d exceeds maxLength %d", *minimum, *maximum)
	}
	return nil
}

func validateLengthValue(rule Rule, value string) string {
	length := utf8.RuneCountInString(value)
	if rule.MinLength != nil && length < *rule.MinLength {
		return fmt.Sprintf("must contain at least %d characters", *rule.MinLength)
	}
	if rule.MaxLength != nil && length > *rule.MaxLength {
		return fmt.Sprintf("must contain at most %d characters", *rule.MaxLength)
	}
	return ""
}
