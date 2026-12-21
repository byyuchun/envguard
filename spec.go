package envguard

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"
)

// Rule describes the constraints for one environment variable.
type Rule struct {
	Required bool `json:"required"`
}

// Spec is a declarative environment validation contract.
type Spec struct {
	Variables map[string]Rule `json:"variables"`
}

// DecodeSpec reads a JSON contract and rejects unknown fields.
func DecodeSpec(r io.Reader) (Spec, error) {
	var spec Spec
	decoder := json.NewDecoder(r)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&spec); err != nil {
		return Spec{}, fmt.Errorf("decode contract: %w", err)
	}
	if err := ensureJSONEnd(decoder); err != nil {
		return Spec{}, err
	}
	if len(spec.Variables) == 0 {
		return Spec{}, fmt.Errorf("contract must define at least one variable")
	}
	for name := range spec.Variables {
		if strings.TrimSpace(name) == "" {
			return Spec{}, fmt.Errorf("contract contains an empty variable name")
		}
	}
	return spec, nil
}

func ensureJSONEnd(decoder *json.Decoder) error {
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		if err == nil {
			return fmt.Errorf("decode contract: multiple JSON values are not allowed")
		}
		return fmt.Errorf("decode contract: %w", err)
	}
	return nil
}

// Validate checks every contract variable in deterministic name order.
func Validate(spec Spec, lookup Lookup) []Violation {
	if lookup == nil {
		lookup = lookupEnvironment
	}
	names := make([]string, 0, len(spec.Variables))
	for name := range spec.Variables {
		names = append(names, name)
	}
	sort.Strings(names)

	var violations []Violation
	for _, name := range names {
		rule := spec.Variables[name]
		value, present := lookup(name)
		if !present {
			if rule.Required {
				violations = append(violations, Violation{Name: name, Message: "is required but not set"})
			}
			continue
		}
		if value == "" && rule.Required {
			violations = append(violations, Violation{Name: name, Message: "must not be empty"})
		}
	}
	return violations
}
