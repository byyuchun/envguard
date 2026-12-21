package envguard

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
)

// Rule describes the constraints for one environment variable.
type Rule struct {
	Required    bool     `json:"required"`
	Type        string   `json:"type,omitempty"`
	Enum        []string `json:"enum,omitempty"`
	Pattern     string   `json:"pattern,omitempty"`
	MinLength   *int     `json:"minLength,omitempty"`
	MaxLength   *int     `json:"maxLength,omitempty"`
	Minimum     *int64   `json:"minimum,omitempty"`
	Maximum     *int64   `json:"maximum,omitempty"`
	Schemes     []string `json:"schemes,omitempty"`
	MinDuration string   `json:"minDuration,omitempty"`
	MaxDuration string   `json:"maxDuration,omitempty"`
}

// Spec is a declarative environment validation contract.
type Spec struct {
	Variables map[string]Rule `json:"variables"`
}

// DecodeSpec reads a JSON contract and rejects unknown fields.
func DecodeSpec(r io.Reader) (Spec, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return Spec{}, fmt.Errorf("read contract: %w", err)
	}
	if err := rejectDuplicateKeys(data); err != nil {
		return Spec{}, fmt.Errorf("decode contract: %w", err)
	}

	var spec Spec
	decoder := json.NewDecoder(bytes.NewReader(data))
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
	for name, rule := range spec.Variables {
		if strings.TrimSpace(name) == "" {
			return Spec{}, fmt.Errorf("contract contains an empty variable name")
		}
		if err := rule.validateDefinition(); err != nil {
			return Spec{}, fmt.Errorf("variable %q: %w", name, err)
		}
	}
	return spec, nil
}

func (r Rule) validateDefinition() error {
	switch r.Type {
	case "", "integer", "boolean", "url", "duration", "ip", "cidr":
	default:
		return fmt.Errorf("unsupported type %q", r.Type)
	}
	if len(r.Enum) > 0 {
		seen := make(map[string]struct{}, len(r.Enum))
		for _, allowed := range r.Enum {
			if allowed == "" {
				return fmt.Errorf("enum values must not be empty")
			}
			if _, exists := seen[allowed]; exists {
				return fmt.Errorf("enum contains duplicate value %q", allowed)
			}
			seen[allowed] = struct{}{}
		}
	}
	if err := validatePatternDefinition(r.Pattern); err != nil {
		return err
	}
	if err := validateLengthDefinition(r.MinLength, r.MaxLength); err != nil {
		return err
	}
	if err := validateNumericDefinition(r); err != nil {
		return err
	}
	if err := validateURLDefinition(r); err != nil {
		return err
	}
	return validateDurationDefinition(r)
}

func validatePatternDefinition(pattern string) error {
	if pattern == "" {
		return nil
	}
	if _, err := regexp.Compile(pattern); err != nil {
		return fmt.Errorf("invalid pattern: %w", err)
	}
	return nil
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
		if value == "" {
			if rule.Required {
				violations = append(violations, Violation{Name: name, Message: "must not be empty"})
			}
			continue
		}
		if message := validateValue(rule, value); message != "" {
			violations = append(violations, Violation{Name: name, Message: message})
		}
	}
	return violations
}

func validateValue(rule Rule, value string) string {
	switch rule.Type {
	case "integer":
		number, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			return "must be a base-10 signed 64-bit integer"
		}
		if message := validateNumericRange(rule, number); message != "" {
			return message
		}
	case "boolean":
		if value != "true" && value != "false" && value != "1" && value != "0" {
			return "must be one of true, false, 1, or 0"
		}
	case "url":
		if message := validateURLValue(rule, value); message != "" {
			return message
		}
	case "duration":
		if message := validateDurationValue(rule, value); message != "" {
			return message
		}
	case "ip":
		if message := validateIPValue(value); message != "" {
			return message
		}
	case "cidr":
		if message := validateCIDRValue(value); message != "" {
			return message
		}
	}
	if len(rule.Enum) > 0 && !slices.Contains(rule.Enum, value) {
		return "must be one of " + strings.Join(rule.Enum, ", ")
	}
	if rule.Pattern != "" {
		matched, err := regexp.MatchString(rule.Pattern, value)
		if err != nil {
			return "has an invalid pattern"
		}
		if !matched {
			return fmt.Sprintf("must match pattern %q", rule.Pattern)
		}
	}
	if message := validateLengthValue(rule, value); message != "" {
		return message
	}
	return ""
}
