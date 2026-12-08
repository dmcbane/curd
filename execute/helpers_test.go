package execute_test

import (
	"io"
	"os"
	"testing"

	"gopkg.in/yaml.v3"
)

// Shared helpers for the execute_test package (used by execute_test.go and
// security_test.go).

// captureStdout runs fn while capturing everything written to os.Stdout and
// returns it as a string.
func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	oldStdout := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("Failed to create pipe: %v", err)
	}
	os.Stdout = w
	defer func() { os.Stdout = oldStdout }()

	fn()

	if err := w.Close(); err != nil {
		t.Fatalf("Failed to close pipe writer: %v", err)
	}
	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("Failed to read captured stdout: %v", err)
	}
	return string(out)
}

// createTempConfigFile writes content as YAML to a new temp file and returns
// its path. Callers are responsible for removing it.
func createTempConfigFile(t *testing.T, content map[string]string) string {
	t.Helper()
	tmpfile, err := os.CreateTemp("", "curd_config_test_*.yaml")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer tmpfile.Close()

	marshaledContent, err := yaml.Marshal(content)
	if err != nil {
		t.Fatalf("Failed to marshal content for temp file: %v", err)
	}

	if _, err := tmpfile.Write(marshaledContent); err != nil {
		t.Fatalf("Failed to write to temp file: %v", err)
	}
	return tmpfile.Name()
}

// contains reports whether slice holds item.
func contains(slice []string, item string) bool {
	for _, value := range slice {
		if value == item {
			return true
		}
	}
	return false
}

// captureStderr runs fn while capturing everything written to os.Stderr.
func captureStderr(t *testing.T, fn func()) string {
	t.Helper()
	old := os.Stderr
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("Failed to create pipe: %v", err)
	}
	os.Stderr = w
	defer func() { os.Stderr = old }()

	fn()

	if err := w.Close(); err != nil {
		t.Fatalf("Failed to close pipe writer: %v", err)
	}
	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("Failed to read captured stderr: %v", err)
	}
	return string(out)
}
