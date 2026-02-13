package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoad(t *testing.T) {
	// Save original env var and restore after test
	originalEnv := os.Getenv(EnvConfigPath)
	defer os.Setenv(EnvConfigPath, originalEnv)

	t.Run("load valid config file", func(t *testing.T) {
		// Create temp config
		tmpFile, err := os.CreateTemp("", "test-config-*.yaml")
		if err != nil {
			t.Fatal(err)
		}
		defer os.Remove(tmpFile.Name())

		configContent := `repository_paths:
  - ~/projects/repo1
  - /absolute/repo2
`
		if _, err := tmpFile.WriteString(configContent); err != nil {
			t.Fatal(err)
		}
		tmpFile.Close()

		// Set env var to point to temp config
		os.Setenv(EnvConfigPath, tmpFile.Name())

		// Load config
		cfg, err := Load()
		if err != nil {
			t.Fatalf("Load() failed: %v", err)
		}

		// Check paths were loaded and expanded
		if len(cfg.RepositoryPaths) != 2 {
			t.Errorf("got %d paths, want 2", len(cfg.RepositoryPaths))
		}

		// First path should be expanded from ~
		home, _ := os.UserHomeDir()
		expected := filepath.Join(home, "projects/repo1")
		if cfg.RepositoryPaths[0] != expected {
			t.Errorf("RepositoryPaths[0] = %q, want %q", cfg.RepositoryPaths[0], expected)
		}

		// Second path should remain absolute
		if cfg.RepositoryPaths[1] != "/absolute/repo2" {
			t.Errorf("RepositoryPaths[1] = %q, want %q", cfg.RepositoryPaths[1], "/absolute/repo2")
		}
	})

	t.Run("missing config returns default", func(t *testing.T) {
		// Set env var to non-existent file
		os.Setenv(EnvConfigPath, "/non/existent/config.yaml")

		cfg, err := Load()
		if err != nil {
			t.Fatalf("Load() failed: %v", err)
		}

		// Should return default config with empty paths
		if len(cfg.RepositoryPaths) != 0 {
			t.Errorf("got %d paths, want 0 (default config)", len(cfg.RepositoryPaths))
		}
	})

	t.Run("invalid yaml returns error", func(t *testing.T) {
		// Create temp file with invalid YAML
		tmpFile, err := os.CreateTemp("", "test-config-*.yaml")
		if err != nil {
			t.Fatal(err)
		}
		defer os.Remove(tmpFile.Name())

		invalidYAML := "invalid: yaml: content: ["
		if _, err := tmpFile.WriteString(invalidYAML); err != nil {
			t.Fatal(err)
		}
		tmpFile.Close()

		os.Setenv(EnvConfigPath, tmpFile.Name())

		_, err = Load()
		if err == nil {
			t.Error("Load() should return error for invalid YAML")
		}
	})
}

func TestDefaultPath(t *testing.T) {
	path := DefaultPath()

	home, _ := os.UserHomeDir()
	expected := filepath.Join(home, ".config", DefaultConfigDir, DefaultConfigFile)

	if path != expected {
		t.Errorf("DefaultPath() = %q, want %q", path, expected)
	}
}

func TestResolvePath(t *testing.T) {
	// Save and restore env var
	originalEnv := os.Getenv(EnvConfigPath)
	defer os.Setenv(EnvConfigPath, originalEnv)

	t.Run("env var takes priority", func(t *testing.T) {
		testPath := "/custom/path/config.yaml"
		os.Setenv(EnvConfigPath, testPath)

		result := ResolvePath()
		if result != testPath {
			t.Errorf("ResolvePath() = %q, want %q", result, testPath)
		}
	})

	t.Run("env var with tilde gets expanded", func(t *testing.T) {
		os.Setenv(EnvConfigPath, "~/custom/config.yaml")

		result := ResolvePath()
		home, _ := os.UserHomeDir()
		expected := filepath.Join(home, "custom/config.yaml")

		if result != expected {
			t.Errorf("ResolvePath() = %q, want %q", result, expected)
		}
	})

	t.Run("default path when no env var", func(t *testing.T) {
		os.Unsetenv(EnvConfigPath)

		result := ResolvePath()
		expected := DefaultPath()

		if result != expected {
			t.Errorf("ResolvePath() = %q, want %q", result, expected)
		}
	})
}
