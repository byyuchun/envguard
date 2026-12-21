package envguard

import "testing"

func TestBooleanRule(t *testing.T) {
	spec := Spec{Variables: map[string]Rule{"FEATURE": {Type: "boolean"}}}
	for _, value := range []string{"true", "false", "1", "0"} {
		t.Run("accept_"+value, func(t *testing.T) {
			lookup := func(string) (string, bool) { return value, true }
			if got := Validate(spec, lookup); len(got) != 0 {
				t.Fatalf("Validate() = %#v, want no violations", got)
			}
		})
	}
	for _, value := range []string{"TRUE", "yes", "on", "2", " true"} {
		t.Run("reject_"+value, func(t *testing.T) {
			lookup := func(string) (string, bool) { return value, true }
			got := Validate(spec, lookup)
			if len(got) != 1 || got[0].Name != "FEATURE" {
				t.Fatalf("Validate() = %#v, want FEATURE violation", got)
			}
		})
	}
}

func TestEmptyOptionalValueSkipsTypeValidation(t *testing.T) {
	spec := Spec{Variables: map[string]Rule{"FEATURE": {Type: "boolean"}}}
	lookup := func(string) (string, bool) { return "", true }
	if got := Validate(spec, lookup); len(got) != 0 {
		t.Fatalf("Validate() = %#v, want empty optional value ignored", got)
	}
}
