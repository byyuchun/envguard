package envguard

import (
	"strings"
	"testing"
)

func TestURLRuleAcceptsAbsoluteServiceURLs(t *testing.T) {
	spec := Spec{Variables: map[string]Rule{"DATABASE_URL": {
		Type:    "url",
		Schemes: []string{"postgres", "postgresql"},
	}}}
	for _, value := range []string{
		"postgres://user:secret@db.example.com:5432/app?sslmode=require",
		"postgresql://localhost/app",
	} {
		lookup := func(string) (string, bool) { return value, true }
		if got := Validate(spec, lookup); len(got) != 0 {
			t.Errorf("Validate() = %#v for %q, want valid URL", got, value)
		}
	}
}

func TestURLRuleRejectsInvalidValuesWithoutEchoingThem(t *testing.T) {
	spec := Spec{Variables: map[string]Rule{"SERVICE_URL": {Type: "url"}}}
	for _, value := range []string{"localhost:8080", "/relative/path", "https://", "https://example.com/%zz"} {
		lookup := func(string) (string, bool) { return value, true }
		got := Validate(spec, lookup)
		if len(got) != 1 || !strings.Contains(got[0].Message, "absolute URL") {
			t.Errorf("Validate(%q) = %#v, want URL violation", value, got)
		}
		if strings.Contains(got[0].Error(), value) {
			t.Errorf("diagnostic echoed input %q", value)
		}
	}
}

func TestURLSchemeAllowlist(t *testing.T) {
	spec := Spec{Variables: map[string]Rule{"SERVICE_URL": {
		Type: "url", Schemes: []string{"https"},
	}}}
	lookup := func(string) (string, bool) { return "http://example.com", true }
	got := Validate(spec, lookup)
	if len(got) != 1 || !strings.Contains(got[0].Message, "https") {
		t.Fatalf("Validate() = %#v, want scheme diagnostic", got)
	}
}

func TestDecodeSpecRejectsInvalidSchemeDefinitions(t *testing.T) {
	for _, rule := range []string{
		`{"type":"string","schemes":["https"]}`,
		`{"type":"url","schemes":["HTTPS"]}`,
		`{"type":"url","schemes":["https","https"]}`,
	} {
		input := `{"variables":{"SERVICE_URL":` + rule + `}}`
		if _, err := DecodeSpec(strings.NewReader(input)); err == nil {
			t.Errorf("DecodeSpec(%s) succeeded, want error", input)
		}
	}
}
