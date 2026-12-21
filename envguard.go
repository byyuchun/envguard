// Package envguard validates process environment variables.
package envguard

import (
	"fmt"
	"os"
	"sort"
)

// Violation describes an environment variable that does not satisfy a rule.
type Violation struct {
	Name    string
	Message string
}

func (v Violation) Error() string {
	return fmt.Sprintf("%s: %s", v.Name, v.Message)
}

// Lookup retrieves an environment value and reports whether it is present.
type Lookup func(name string) (string, bool)

// ValidateRequired checks that every name has a non-empty value.
func lookupEnvironment(name string) (string, bool) {
	return os.LookupEnv(name)
}

// ValidateRequired checks that every name has a non-empty value.
func ValidateRequired(names []string, lookup Lookup) []Violation {
	if lookup == nil {
		lookup = lookupEnvironment
	}
	unique := make(map[string]struct{}, len(names))
	for _, name := range names {
		unique[name] = struct{}{}
	}
	ordered := make([]string, 0, len(unique))
	for name := range unique {
		ordered = append(ordered, name)
	}
	sort.Strings(ordered)

	var violations []Violation
	for _, name := range ordered {
		value, present := lookup(name)
		if !present {
			violations = append(violations, Violation{Name: name, Message: "is required but not set"})
		} else if value == "" {
			violations = append(violations, Violation{Name: name, Message: "must not be empty"})
		}
	}
	return violations
}
