package main

import (
	"bytes"
	"os"
	"path/filepath"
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

func TestRunValidateContract(t *testing.T) {
	t.Setenv("ENVGUARD_TEST_TOKEN", "secret")
	path := filepath.Join(t.TempDir(), "envguard.json")
	contract := []byte(`{"variables":{"ENVGUARD_TEST_TOKEN":{"required":true}}}`)
	if err := os.WriteFile(path, contract, 0o600); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	if code := run([]string{"validate", "--config", path}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit code = %d, stderr = %q", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "1 contract variable") {
		t.Fatalf("stdout = %q, want success summary", stdout.String())
	}
}

func TestRunValidateRejectsMalformedContract(t *testing.T) {
	path := writeContract(t, `{"variables":`)
	var stdout, stderr bytes.Buffer
	if code := run([]string{"validate", "--config", path}, &stdout, &stderr); code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
}

func TestRunValidateReportsInvalidBoolean(t *testing.T) {
	t.Setenv("ENVGUARD_TEST_FLAG", "yes")
	path := writeContract(t, `{"variables":{"ENVGUARD_TEST_FLAG":{"type":"boolean"}}}`)
	var stdout, stderr bytes.Buffer
	if code := run([]string{"validate", "--config", path}, &stdout, &stderr); code != 1 {
		t.Fatalf("exit code = %d, want 1", code)
	}
	if !strings.Contains(stderr.String(), "true, false, 1, or 0") {
		t.Fatalf("stderr = %q, want boolean diagnostic", stderr.String())
	}
}

func TestRunValidateReportsInvalidPatternValue(t *testing.T) {
	t.Setenv("ENVGUARD_TEST_ENV", "staging")
	path := writeContract(t, `{"variables":{"ENVGUARD_TEST_ENV":{"pattern":"^(dev|prod)$"}}}`)
	var stdout, stderr bytes.Buffer
	if code := run([]string{"validate", "--config", path}, &stdout, &stderr); code != 1 {
		t.Fatalf("exit code = %d, want 1", code)
	}
	if !strings.Contains(stderr.String(), "must match pattern") {
		t.Fatalf("stderr = %q, want pattern diagnostic", stderr.String())
	}
}

func TestRunValidateRejectsInvalidPatternDefinition(t *testing.T) {
	path := writeContract(t, `{"variables":{"TOKEN":{"pattern":"["}}}`)
	var stdout, stderr bytes.Buffer
	if code := run([]string{"validate", "--config", path}, &stdout, &stderr); code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "invalid pattern") {
		t.Fatalf("stderr = %q, want invalid-pattern diagnostic", stderr.String())
	}
}

func TestRunValidateReportsLengthViolation(t *testing.T) {
	t.Setenv("ENVGUARD_TEST_TOKEN", "short")
	path := writeContract(t, `{"variables":{"ENVGUARD_TEST_TOKEN":{"minLength":8}}}`)
	var stdout, stderr bytes.Buffer
	if code := run([]string{"validate", "--config", path}, &stdout, &stderr); code != 1 {
		t.Fatalf("exit code = %d, want 1", code)
	}
	if !strings.Contains(stderr.String(), "at least 8") {
		t.Fatalf("stderr = %q, want length diagnostic", stderr.String())
	}
}

func TestRunValidateRejectsFractionalLength(t *testing.T) {
	path := writeContract(t, `{"variables":{"TOKEN":{"minLength":1.5}}}`)
	var stdout, stderr bytes.Buffer
	if code := run([]string{"validate", "--config", path}, &stdout, &stderr); code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
}

func TestRunValidateReportsNumericRange(t *testing.T) {
	t.Setenv("ENVGUARD_TEST_WORKERS", "0")
	path := writeContract(t, `{"variables":{"ENVGUARD_TEST_WORKERS":{"type":"integer","minimum":1}}}`)
	var stdout, stderr bytes.Buffer
	if code := run([]string{"validate", "--config", path}, &stdout, &stderr); code != 1 {
		t.Fatalf("exit code = %d, want 1", code)
	}
	if !strings.Contains(stderr.String(), "must be at least 1") {
		t.Fatalf("stderr = %q, want range diagnostic", stderr.String())
	}
}

func TestRunValidateReportsInvalidURL(t *testing.T) {
	t.Setenv("ENVGUARD_TEST_SERVICE_URL", "localhost:8080")
	path := writeContract(t, `{"variables":{"ENVGUARD_TEST_SERVICE_URL":{"type":"url","schemes":["https"]}}}`)
	var stdout, stderr bytes.Buffer
	if code := run([]string{"validate", "--config", path}, &stdout, &stderr); code != 1 {
		t.Fatalf("exit code = %d, want 1", code)
	}
	if !strings.Contains(stderr.String(), "absolute URL") {
		t.Fatalf("stderr = %q, want URL diagnostic", stderr.String())
	}
	if strings.Contains(stderr.String(), "localhost:8080") {
		t.Fatalf("stderr leaked the invalid value: %q", stderr.String())
	}
}

func TestRunValidateReportsDurationRange(t *testing.T) {
	t.Setenv("ENVGUARD_TEST_TIMEOUT", "100ms")
	path := writeContract(t, `{"variables":{"ENVGUARD_TEST_TIMEOUT":{"type":"duration","minDuration":"1s"}}}`)
	var stdout, stderr bytes.Buffer
	if code := run([]string{"validate", "--config", path}, &stdout, &stderr); code != 1 {
		t.Fatalf("exit code = %d, want 1", code)
	}
	if !strings.Contains(stderr.String(), "at least 1s") {
		t.Fatalf("stderr = %q, want duration range diagnostic", stderr.String())
	}
}

func TestRunValidateRejectsDuplicateVariableName(t *testing.T) {
	path := writeContract(t, `{"variables":{"TOKEN":{"required":true},"TOKEN":{"required":false}}}`)
	var stdout, stderr bytes.Buffer
	if code := run([]string{"validate", "--config", path}, &stdout, &stderr); code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "duplicate JSON object key") {
		t.Fatalf("stderr = %q, want duplicate-key diagnostic", stderr.String())
	}
}

func TestRunValidateReportsInvalidCIDR(t *testing.T) {
	t.Setenv("ENVGUARD_TEST_NETWORK", "10.0.0.1")
	path := writeContract(t, `{"variables":{"ENVGUARD_TEST_NETWORK":{"type":"cidr"}}}`)
	var stdout, stderr bytes.Buffer
	if code := run([]string{"validate", "--config", path}, &stdout, &stderr); code != 1 {
		t.Fatalf("exit code = %d, want 1", code)
	}
	if !strings.Contains(stderr.String(), "valid CIDR prefix") {
		t.Fatalf("stderr = %q, want CIDR diagnostic", stderr.String())
	}
}

func writeContract(t *testing.T, contents string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "envguard.json")
	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}
