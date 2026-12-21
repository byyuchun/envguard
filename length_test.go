package envguard

import (
	"strings"
	"testing"
)

func intPointer(value int) *int { return &value }

func TestLengthBoundsAreInclusiveAndCountRunes(t *testing.T) {
	spec := Spec{Variables: map[string]Rule{
		"LABEL": {MinLength: intPointer(2), MaxLength: intPointer(4)},
	}}
	for _, value := range []string{"ab", "éé", "🚀🚀🚀🚀", "abcd"} {
		t.Run(value, func(t *testing.T) {
			lookup := func(string) (string, bool) { return value, true }
			if got := Validate(spec, lookup); len(got) != 0 {
				t.Fatalf("Validate() = %#v, want boundary value accepted", got)
			}
		})
	}
	for _, value := range []string{"a", "abcde", "🚀"} {
		t.Run("reject_"+value, func(t *testing.T) {
			lookup := func(string) (string, bool) { return value, true }
			if got := Validate(spec, lookup); len(got) != 1 {
				t.Fatalf("Validate() = %#v, want one length violation", got)
			}
		})
	}
}

func TestLengthViolationExplainsTheBound(t *testing.T) {
	spec := Spec{Variables: map[string]Rule{"TOKEN": {MinLength: intPointer(8)}}}
	lookup := func(string) (string, bool) { return "short", true }
	got := Validate(spec, lookup)
	if len(got) != 1 || !strings.Contains(got[0].Message, "at least 8") {
		t.Fatalf("Validate() = %#v, want minimum-length message", got)
	}
}

func TestDecodeSpecRejectsInvalidLengthDefinitions(t *testing.T) {
	for _, rule := range []string{
		`{"minLength":-1}`,
		`{"maxLength":-1}`,
		`{"minLength":5,"maxLength":4}`,
	} {
		input := `{"variables":{"TOKEN":` + rule + `}}`
		if _, err := DecodeSpec(strings.NewReader(input)); err == nil {
			t.Errorf("DecodeSpec(%s) succeeded, want error", input)
		}
	}
}
