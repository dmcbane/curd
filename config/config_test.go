package config_test

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/dmcbane/curd/v3/config"
	"gopkg.in/yaml.v3"
)

// Helper function to create a temporary config file for testing
func createTempConfigFile(t *testing.T, content string) string {
	t.Helper()
	tmpfile, err := os.CreateTemp("", "curd_config_test_*.yaml")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer tmpfile.Close()

	if _, err := tmpfile.WriteString(content); err != nil {
		t.Fatalf("Failed to write to temp file: %v", err)
	}
	return tmpfile.Name()
}

func TestNewConfig_ReadConfig(t *testing.T) {
	testCases := []struct {
		name          string
		configFile    string
		fileContent   string
		expectedPaths map[string]string
		expectError   bool
	}{
		{
			name:        "valid config file",
			fileContent: "key1: value1\nkey2: value2\n",
			expectedPaths: map[string]string{
				"key1": "value1",
				"key2": "value2",
			},
			expectError: false,
		},
		{
			name:          "empty config file",
			fileContent:   "",
			expectedPaths: map[string]string{},
			expectError:   false,
		},
		{
			name:          "non-existent config file",
			configFile:    filepath.Join(os.TempDir(), "non_existent.yaml"),
			expectedPaths: map[string]string{}, // Should return empty map, no error
			expectError:   false,
		},
		{
			name:        "invalid yaml",
			fileContent: "key1: value1\nkey2: value2\n  bad-indent: value\n", // Malformed YAML (indentation error)
			expectError: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var configFilePath string
			if tc.configFile != "" {
				configFilePath = tc.configFile
			} else {
				configFilePath = createTempConfigFile(t, tc.fileContent)
				defer os.Remove(configFilePath)
			}

			cfg, err := config.NewConfig(configFilePath)

			if tc.expectError {
				if err == nil {
					t.Errorf("Expected an error but got none")
				}
				return
			}

			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			if cfg == nil {
				t.Fatalf("Config object is nil")
			}

			if cfg.ConfigFile != configFilePath {
				t.Errorf("Expected ConfigFile %q, got %q", configFilePath, cfg.ConfigFile)
			}

			if len(cfg.Paths) != len(tc.expectedPaths) {
				t.Errorf("Expected %d paths, got %d", len(tc.expectedPaths), len(cfg.Paths))
			}

			for k, v := range tc.expectedPaths {
				if val, ok := cfg.Paths[k]; !ok || val != v {
					t.Errorf("Expected path %q:%q, got %q:%q", k, v, k, val)
				}
			}
		})
	}
}

func TestConfig_WriteConfig(t *testing.T) {
	testCases := []struct {
		name            string
		initialPaths    map[string]string
		expectedContent string
		expectError     bool
	}{
		{
			name: "write multiple paths",
			initialPaths: map[string]string{
				"key1": "value1",
				"key2": "value2",
			},
			expectedContent: "key1: value1\nkey2: value2\n", // Order might vary, need to handle
			expectError:     false,
		},
		{
			name:            "write empty paths",
			initialPaths:    map[string]string{},
			expectedContent: "null\n", // YAML marshals empty map to null
			expectError:     false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tmpfile, err := os.CreateTemp("", "curd_write_config_test_*.yaml")
			if err != nil {
				t.Fatalf("Failed to create temp file: %v", err)
			}
			configFilePath := tmpfile.Name()
			tmpfile.Close() // Close to allow WriteFile to work
			defer os.Remove(configFilePath)

			cfg := &config.Config{
				ConfigFile: configFilePath,
				Paths:      tc.initialPaths,
			}

			err = cfg.WriteConfig()

			if tc.expectError {
				if err == nil {
					t.Errorf("Expected an error but got none")
				}
				return
			}

			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			content, err := os.ReadFile(configFilePath)
			if err != nil {
				t.Fatalf("Failed to read written config file: %v", err)
			}

			// For map, order is not guaranteed. We should unmarshal and compare maps.
			var actualPaths map[string]string
			err = yaml.Unmarshal(content, &actualPaths)
			if err != nil {
				t.Fatalf("Failed to unmarshal written content: %v", err)
			}

			if len(actualPaths) != len(tc.initialPaths) {
				t.Errorf("Expected %d paths after writing, got %d", len(tc.initialPaths), len(actualPaths))
			}

			for k, v := range tc.initialPaths {
				if val, ok := actualPaths[k]; !ok || val != v {
					t.Errorf("Expected path %q:%q after writing, got %q:%q", k, v, k, val)
				}
			}
		})
	}
}

func TestUnmarshalNonExistentPath(t *testing.T) {
	content := []byte(`
nonexistent_key: /path/that/does/not/exist
`)
	var paths map[string]string
	err := yaml.Unmarshal(content, &paths)

	if err != nil {
		t.Fatalf("yaml.Unmarshal returned an unexpected error for non-existent path: %v", err)
	}

	expectedPath := "/path/that/does/not/exist"
	if val, ok := paths["nonexistent_key"]; !ok || val != expectedPath {
		t.Errorf("Expected 'nonexistent_key' to be unmarshaled with value %q, got %q (ok: %t)", expectedPath, val, ok)
	}
}

func TestValidateKeyword(t *testing.T) {
	for _, ok := range []string{"proj", "default", "my-proj.v2", "api_server", "a+b", "Ünïcode", "x1"} {
		if err := config.ValidateKeyword(ok); err != nil {
			t.Errorf("ValidateKeyword(%q) = %v, want nil", ok, err)
		}
	}
	for _, bad := range []string{"", "$(touch x)", "`id`", "a b", "a\tb", "a;b", "a|b", "a&b", "x*", "q?", "-x", "a'b", `a"b`, `a\b`, "a:b", "a=b", "~home", "a>b", "a\nb"} {
		if err := config.ValidateKeyword(bad); err == nil {
			t.Errorf("ValidateKeyword(%q) = nil, want an error", bad)
		}
	}
}

// WriteConfig must leave .curdrc private even when an older version or a
// hand edit left it readable by others.
func TestConfig_WriteConfigTightensPermissions(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix permission bits do not apply on Windows")
	}
	path := filepath.Join(t.TempDir(), ".curdrc")
	if err := os.WriteFile(path, []byte("proj: /p\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0o644); err != nil { // defeat the umask
		t.Fatal(err)
	}
	c, err := config.NewConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := c.WriteConfig(); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Fatalf("mode after WriteConfig = %o, want 600", perm)
	}
}
