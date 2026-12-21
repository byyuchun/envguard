package envguard

import (
	"reflect"
	"testing"
)

func TestValidateRequired(t *testing.T) {
	lookup := func(name string) (string, bool) {
		values := map[string]string{"SET": "value", "EMPTY": ""}
		value, ok := values[name]
		return value, ok
	}

	got := ValidateRequired([]string{"MISSING", "EMPTY", "SET", "MISSING"}, lookup)
	want := []Violation{
		{Name: "EMPTY", Message: "must not be empty"},
		{Name: "MISSING", Message: "is required but not set"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ValidateRequired() = %#v, want %#v", got, want)
	}
}

func TestValidateRequiredAcceptsValues(t *testing.T) {
	got := ValidateRequired([]string{"HOME"}, func(string) (string, bool) {
		return "/tmp/example", true
	})
	if len(got) != 0 {
		t.Fatalf("unexpected violations: %v", got)
	}
}
