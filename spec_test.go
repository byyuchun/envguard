package envguard

import (
	"strings"
	"testing"
)

func TestDecodeSpecRejectsUnknownFieldsAndTrailingJSON(t *testing.T) {
	tests := []string{
		`{"variables":{"HOME":{"required":true}},"typo":true}`,
		`{"variables":{"HOME":{"required":true}}} {}`,
		`{"variables":{}}`,
		`{"variables":{" ":{"required":true}}}`,
	}
	for _, input := range tests {
		if _, err := DecodeSpec(strings.NewReader(input)); err == nil {
			t.Errorf("DecodeSpec(%s) succeeded, want error", input)
		}
	}
}

func TestValidateOptionalAndRequiredVariables(t *testing.T) {
	spec := Spec{Variables: map[string]Rule{
		"DATABASE_URL": {Required: true},
		"OPTIONAL":     {Required: false},
	}}
	lookup := func(name string) (string, bool) {
		if name == "DATABASE_URL" {
			return "", true
		}
		return "", false
	}
	got := Validate(spec, lookup)
	if len(got) != 1 || got[0].Name != "DATABASE_URL" {
		t.Fatalf("Validate() = %#v, want only DATABASE_URL", got)
	}
}
