package main

import (
	"bytes"
	"testing"
)

func TestExampleContract(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://localhost/app")
	t.Setenv("API_TOKEN", "0123456789abcdef")
	t.Setenv("PORT", "8080")
	t.Setenv("ENVIRONMENT", "staging")
	t.Setenv("ENABLE_METRICS", "true")
	t.Setenv("REQUEST_TIMEOUT", "5s")
	t.Setenv("BIND_ADDRESS", "127.0.0.1")
	t.Setenv("LOG_LEVEL", "info")

	var stdout, stderr bytes.Buffer
	code := run([]string{"validate", "--config", "../../examples/envguard.json"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("example contract failed with %d: %s", code, stderr.String())
	}
}
