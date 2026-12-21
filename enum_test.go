package envguard

import (
	"strings"
	"testing"
)

func TestEnumRule(t *testing.T) {
	spec := Spec{Variables: map[string]Rule{
		"LOG_LEVEL": {Enum: []string{"debug", "info", "error"}},
		"WORKERS":   {Type: "integer", Enum: []string{"1", "2"}},
	}}
	lookup := func(name string) (string, bool) {
		if name == "LOG_LEVEL" {
			return "trace", true
		}
		return "3", true
	}
	got := Validate(spec, lookup)
	if len(got) != 2 {
		t.Fatalf("Validate() returned %d violations, want 2: %#v", len(got), got)
	}
	if !strings.Contains(got[0].Message, "debug, info, error") {
		t.Errorf("LOG_LEVEL violation = %q, want allowed values", got[0].Message)
	}
}

func TestDecodeSpecRejectsInvalidEnumDefinitions(t *testing.T) {
	for _, rule := range []string{
		`{"enum":["debug","debug"]}`,
		`{"enum":[""]}`,
	} {
		input := `{"variables":{"LOG_LEVEL":` + rule + `}}`
		if _, err := DecodeSpec(strings.NewReader(input)); err == nil {
			t.Errorf("DecodeSpec(%s) succeeded, want error", input)
		}
	}
}
