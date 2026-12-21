package envguard

import (
	"strings"
	"testing"
)

func TestPatternRule(t *testing.T) {
	spec := Spec{Variables: map[string]Rule{
		"ENV_NAME": {Pattern: `^(dev|prod)$`},
	}}
	lookup := func(name string) (string, bool) { return "staging", true }
	got := Validate(spec, lookup)
	if len(got) != 1 || !strings.Contains(got[0].Message, `^(dev|prod)$`) {
		t.Fatalf("Validate() = %#v, want pattern diagnostic", got)
	}

	lookup = func(name string) (string, bool) { return "prod", true }
	if got := Validate(spec, lookup); len(got) != 0 {
		t.Fatalf("Validate() = %#v, want anchored match", got)
	}
}

func TestPatternIsUnanchoredByDefault(t *testing.T) {
	spec := Spec{Variables: map[string]Rule{"TOKEN": {Pattern: `[A-Z]{3}`}}}
	lookup := func(name string) (string, bool) { return "prefix-ABC-suffix", true }
	if got := Validate(spec, lookup); len(got) != 0 {
		t.Fatalf("Validate() = %#v, want substring match", got)
	}
}

func TestDecodeSpecRejectsInvalidPattern(t *testing.T) {
	input := `{"variables":{"TOKEN":{"pattern":"[unterminated"}}}`
	if _, err := DecodeSpec(strings.NewReader(input)); err == nil {
		t.Fatal("DecodeSpec() succeeded, want invalid-regexp error")
	}
}
