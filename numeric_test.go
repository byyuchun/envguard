package envguard

import (
	"strings"
	"testing"
)

func int64Pointer(value int64) *int64 { return &value }

func TestNumericRangeIsInclusive(t *testing.T) {
	spec := Spec{Variables: map[string]Rule{
		"WORKERS": {Type: "integer", Minimum: int64Pointer(1), Maximum: int64Pointer(8)},
	}}
	for _, value := range []string{"1", "8"} {
		lookup := func(string) (string, bool) { return value, true }
		if got := Validate(spec, lookup); len(got) != 0 {
			t.Errorf("Validate(%q) = %#v, want boundary accepted", value, got)
		}
	}
	for value, fragment := range map[string]string{"0": "at least 1", "9": "at most 8"} {
		lookup := func(string) (string, bool) { return value, true }
		got := Validate(spec, lookup)
		if len(got) != 1 || !strings.Contains(got[0].Message, fragment) {
			t.Errorf("Validate(%q) = %#v, want %q", value, got, fragment)
		}
	}
}

func TestDecodeSpecRejectsInvalidNumericRanges(t *testing.T) {
	for _, rule := range []string{
		`{"minimum":5,"maximum":4}`,
		`{"type":"string","minimum":1}`,
	} {
		input := `{"variables":{"WORKERS":` + rule + `}}`
		if _, err := DecodeSpec(strings.NewReader(input)); err == nil {
			t.Errorf("DecodeSpec(%s) succeeded, want error", input)
		}
	}
}
