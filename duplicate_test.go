package envguard

import (
	"strings"
	"testing"
)

func TestDecodeSpecRejectsDuplicateKeysAtEveryLevel(t *testing.T) {
	inputs := map[string]string{
		"top level": `{"variables":{},"variables":{}}`,
		"variable":  `{"variables":{"PORT":{"required":true},"PORT":{"type":"integer"}}}`,
		"rule":      `{"variables":{"PORT":{"required":true,"required":false}}}`,
	}
	for name, input := range inputs {
		t.Run(name, func(t *testing.T) {
			_, err := DecodeSpec(strings.NewReader(input))
			if err == nil || !strings.Contains(err.Error(), "duplicate JSON object key") {
				t.Fatalf("DecodeSpec() error = %v, want duplicate-key error", err)
			}
		})
	}
}

func TestDecodeSpecAcceptsDistinctNestedKeys(t *testing.T) {
	input := `{"variables":{"PORT":{"required":true,"type":"integer"},"HOST":{"required":true}}}`
	if _, err := DecodeSpec(strings.NewReader(input)); err != nil {
		t.Fatalf("DecodeSpec() rejected distinct keys: %v", err)
	}
}
