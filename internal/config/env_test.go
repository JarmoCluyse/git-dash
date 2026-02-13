package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadEnvDevelopment(t *testing.T) {
	// Save original working directory
	originalWd, _ := os.Getwd()
	defer os.Chdir(originalWd)

	// Create a temporary directory with env.development file
	tmpDir := t.TempDir()
	os.Chdir(tmpDir)

	// Create env.development file
	envContent := `# Test env file
export GIT_DASH_CONFIG="$(pwd)/test-config.yaml"
ANOTHER_VAR=test_value
`
	envFile := filepath.Join(tmpDir, "env.development")
	err := os.WriteFile(envFile, []byte(envContent), 0644)
	if err != nil {
		t.Fatalf("Failed to create env.development: %v", err)
	}

	// Clear environment
	originalEnv := os.Getenv(EnvConfigPath)
	defer os.Setenv(EnvConfigPath, originalEnv)
	os.Unsetenv(EnvConfigPath)

	// Call loadEnvDevelopment
	loadEnvDevelopment()

	// Verify environment variable was set
	configPath := os.Getenv(EnvConfigPath)
	expectedPath := filepath.Join(tmpDir, "test-config.yaml")

	if configPath != expectedPath {
		t.Errorf("Expected GIT_DASH_CONFIG=%s, got %s", expectedPath, configPath)
	}

	// Verify $(pwd) was expanded
	if configPath == "$(pwd)/test-config.yaml" {
		t.Error("$(pwd) was not expanded")
	}
}

func TestLoadEnvDevelopmentNoFile(t *testing.T) {
	// Save original working directory
	originalWd, _ := os.Getwd()
	defer os.Chdir(originalWd)

	// Create a temporary directory WITHOUT env.development file
	tmpDir := t.TempDir()
	os.Chdir(tmpDir)

	// Clear environment
	originalEnv := os.Getenv(EnvConfigPath)
	defer os.Setenv(EnvConfigPath, originalEnv)
	os.Unsetenv(EnvConfigPath)

	// Call loadEnvDevelopment (should not panic)
	loadEnvDevelopment()

	// Verify environment variable was NOT set
	configPath := os.Getenv(EnvConfigPath)
	if configPath != "" {
		t.Errorf("Expected empty GIT_DASH_CONFIG, got %s", configPath)
	}
}

func TestResolvePathWithEnvDevelopment(t *testing.T) {
	// Save original working directory and env
	originalWd, _ := os.Getwd()
	originalEnv := os.Getenv(EnvConfigPath)
	defer func() {
		os.Chdir(originalWd)
		os.Setenv(EnvConfigPath, originalEnv)
	}()

	// Create a temporary directory with env.development file
	tmpDir := t.TempDir()
	os.Chdir(tmpDir)

	// Create env.development file
	envContent := `export GIT_DASH_CONFIG="$(pwd)/my-config.yaml"`
	envFile := filepath.Join(tmpDir, "env.development")
	err := os.WriteFile(envFile, []byte(envContent), 0644)
	if err != nil {
		t.Fatalf("Failed to create env.development: %v", err)
	}

	// Clear environment
	os.Unsetenv(EnvConfigPath)

	// Call ResolvePath (should load env.development)
	path := ResolvePath()

	expectedPath := filepath.Join(tmpDir, "my-config.yaml")
	if path != expectedPath {
		t.Errorf("Expected path=%s, got %s", expectedPath, path)
	}
}

func TestResolvePathWithLocalConfigDevelopment(t *testing.T) {
	// Save original working directory and env
	originalWd, _ := os.Getwd()
	originalEnv := os.Getenv(EnvConfigPath)
	defer func() {
		os.Chdir(originalWd)
		os.Setenv(EnvConfigPath, originalEnv)
	}()

	// Create a temporary directory with config.development.yaml file
	tmpDir := t.TempDir()
	os.Chdir(tmpDir)

	// Create config.development.yaml file
	configContent := `repository_paths:
  - /test/repo
`
	configFile := filepath.Join(tmpDir, "config.development.yaml")
	err := os.WriteFile(configFile, []byte(configContent), 0644)
	if err != nil {
		t.Fatalf("Failed to create config.development.yaml: %v", err)
	}

	// Clear environment
	os.Unsetenv(EnvConfigPath)

	// Call ResolvePath (should find config.development.yaml)
	path := ResolvePath()

	if path != configFile {
		t.Errorf("Expected path=%s, got %s", configFile, path)
	}
}
