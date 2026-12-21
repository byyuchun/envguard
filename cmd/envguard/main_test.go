package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunMissingVariable(t *testing.T) {
	t.Setenv("ENVGUARD_TEST_PRESENT", "")
	var stdout, stderr bytes.Buffer
	code := run([]string{"check", "ENVGUARD_TEST_PRESENT"}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("exit code = %d, want 1", code)
	}
	if !strings.Contains(stderr.String(), "must not be empty") {
		t.Fatalf("stderr = %q, want empty-value diagnostic", stderr.String())
	}
}

func TestRunRequiresNames(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"check"}, &stdout, &stderr); code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
}
