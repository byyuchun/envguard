package envguard

import (
	"strings"
	"testing"
)

func TestIntegerRule(t *testing.T) {
	spec := Spec{Variables: map[string]Rule{"PORT": {Type: "integer"}}}
	for _, value := range []string{"0", "-12", "8080", "+42"} {
		t.Run(value, func(t *testing.T) {
			lookup := func(string) (string, bool) { return value, true }
			if got := Validate(spec, lookup); len(got) != 0 {
				t.Fatalf("Validate() = %#v, want no violations", got)
			}
		})
	}
	for _, value := range []string{"1.5", "0x10", " 80", "9223372036854775808"} {
		t.Run(value, func(t *testing.T) {
			lookup := func(string) (string, bool) { return value, true }
			got := Validate(spec, lookup)
			if len(got) != 1 || !strings.Contains(got[0].Message, "integer") {
				t.Fatalf("Validate() = %#v, want integer violation", got)
			}
		})
	}
}

func TestDecodeSpecRejectsUnsupportedType(t *testing.T) {
	input := `{"variables":{"PORT":{"type":"floating-point"}}}`
	if _, err := DecodeSpec(strings.NewReader(input)); err == nil {
		t.Fatal("DecodeSpec() succeeded, want unsupported-type error")
	}
}
