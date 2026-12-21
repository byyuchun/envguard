package envguard

import (
	"strings"
	"testing"
)

func TestDurationRuleAcceptsGoSyntaxAndBoundaries(t *testing.T) {
	spec := Spec{Variables: map[string]Rule{"TIMEOUT": {
		Type: "duration", MinDuration: "1s", MaxDuration: "30s",
	}}}
	for _, value := range []string{"1s", "30s", "1500ms"} {
		lookup := func(string) (string, bool) { return value, true }
		if got := Validate(spec, lookup); len(got) != 0 {
			t.Errorf("Validate(%q) = %#v, want valid duration", value, got)
		}
	}
}

func TestDurationRuleRejectsMalformedAndOutOfRangeValues(t *testing.T) {
	spec := Spec{Variables: map[string]Rule{"TIMEOUT": {
		Type: "duration", MinDuration: "1s", MaxDuration: "30s",
	}}}
	for value, fragment := range map[string]string{
		"ten-seconds": "valid Go duration",
		"500ms":       "at least 1s",
		"31s":         "at most 30s",
	} {
		lookup := func(string) (string, bool) { return value, true }
		got := Validate(spec, lookup)
		if len(got) != 1 || !strings.Contains(got[0].Message, fragment) {
			t.Errorf("Validate(%q) = %#v, want %q", value, got, fragment)
		}
	}
}

func TestDecodeSpecRejectsInvalidDurationDefinitions(t *testing.T) {
	for _, rule := range []string{
		`{"minDuration":"soon"}`,
		`{"maxDuration":"later"}`,
		`{"minDuration":"30s","maxDuration":"1s"}`,
		`{"type":"integer","minDuration":"1s"}`,
	} {
		input := `{"variables":{"TIMEOUT":` + rule + `}}`
		if _, err := DecodeSpec(strings.NewReader(input)); err == nil {
			t.Errorf("DecodeSpec(%s) succeeded, want error", input)
		}
	}
}
