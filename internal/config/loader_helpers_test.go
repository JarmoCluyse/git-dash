package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestExpandPath(t *testing.T) {
	home, _ := os.UserHomeDir()

	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "tilde expansion",
			input:    "~/projects/repo",
			expected: filepath.Join(home, "projects/repo"),
		},
		{
			name:     "env var expansion",
			input:    "$HOME/projects",
			expected: filepath.Join(home, "projects"),
		},
		{
			name:     "absolute path unchanged",
			input:    "/absolute/path",
			expected: "/absolute/path",
		},
		{
			name:     "relative path unchanged",
			input:    "relative/path",
			expected: "relative/path",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := expandPath(tt.input)
			if result != tt.expected {
				t.Errorf("expandPath(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestExpandPaths(t *testing.T) {
	home, _ := os.UserHomeDir()

	cfg := &Config{
		RepositoryPaths: []string{
			"~/repo1",
			"/absolute/repo2",
			"$HOME/repo3",
		},
	}

	expandPaths(cfg)

	expected := []string{
		filepath.Join(home, "repo1"),
		"/absolute/repo2",
		filepath.Join(home, "repo3"),
	}

	for i, path := range cfg.RepositoryPaths {
		if path != expected[i] {
			t.Errorf("RepositoryPaths[%d] = %q, want %q", i, path, expected[i])
		}
	}
}

func TestFileExists(t *testing.T) {
	// Create a temp file
	tmpFile, err := os.CreateTemp("", "test-config-*.yaml")
	if err != nil {
		t.Fatal(err)
	}
	tmpFile.Close()
	defer os.Remove(tmpFile.Name())

	// Create a temp directory
	tmpDir, err := os.MkdirTemp("", "test-config-dir-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	tests := []struct {
		name     string
		path     string
		expected bool
	}{
		{
			name:     "existing file",
			path:     tmpFile.Name(),
			expected: true,
		},
		{
			name:     "non-existent file",
			path:     "/non/existent/file.yaml",
			expected: false,
		},
		{
			name:     "directory not file",
			path:     tmpDir,
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := fileExists(tt.path)
			if result != tt.expected {
				t.Errorf("fileExists(%q) = %v, want %v", tt.path, result, tt.expected)
			}
		})
	}
}

func TestParseYAML(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		wantError bool
		expected  *Config
	}{
		{
			name: "valid config",
			input: `repository_paths:
  - /path/to/repo1
  - /path/to/repo2
`,
			wantError: false,
			expected: &Config{
				RepositoryPaths: []string{"/path/to/repo1", "/path/to/repo2"},
			},
		},
		{
			name: "empty config",
			input: `repository_paths: []
`,
			wantError: false,
			expected: &Config{
				RepositoryPaths: []string{},
			},
		},
		{
			name:      "invalid yaml",
			input:     "invalid: yaml: content: [",
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := parseYAML([]byte(tt.input))

			if tt.wantError {
				if err == nil {
					t.Error("expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if len(result.RepositoryPaths) != len(tt.expected.RepositoryPaths) {
				t.Errorf("got %d paths, want %d", len(result.RepositoryPaths), len(tt.expected.RepositoryPaths))
				return
			}

			for i, path := range result.RepositoryPaths {
				if path != tt.expected.RepositoryPaths[i] {
					t.Errorf("RepositoryPaths[%d] = %q, want %q", i, path, tt.expected.RepositoryPaths[i])
				}
			}
		})
	}
}

func TestValidate(t *testing.T) {
	// Currently validation is minimal, just ensure it doesn't error
	cfg := &Config{
		RepositoryPaths: []string{"/path/to/repo"},
	}

	err := validate(cfg)
	if err != nil {
		t.Errorf("validate() returned unexpected error: %v", err)
	}
}
