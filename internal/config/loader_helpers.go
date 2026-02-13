package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// expandPath expands ~ and environment variables in paths
func expandPath(path string) string {
	// Handle ~ for home directory
	if strings.HasPrefix(path, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return path
		}
		return filepath.Join(home, path[2:])
	}

	// Handle $VAR and ${VAR} environment variables
	return os.ExpandEnv(path)
}

// expandPaths expands all repository paths in the config
func expandPaths(cfg *Config) {
	for i, path := range cfg.RepositoryPaths {
		cfg.RepositoryPaths[i] = expandPath(path)
	}
}

// fileExists checks if a file exists
func fileExists(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return !info.IsDir()
}

// readConfigFile reads the config file contents
func readConfigFile(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read file: %w", err)
	}
	return data, nil
}

// parseYAML unmarshals YAML data into a Config struct
func parseYAML(data []byte) (*Config, error) {
	cfg := &Config{}
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("unmarshal yaml: %w", err)
	}
	return cfg, nil
}

// validate performs basic validation on the config
func validate(cfg *Config) error {
	// Currently minimal validation
	// Could add path existence checks, etc. in the future
	return nil
}

// loadEnvDevelopment loads environment variables from env.development file if it exists
// This is a simple implementation that looks for KEY=VALUE lines
func loadEnvDevelopment() {
	cwd, err := os.Getwd()
	if err != nil {
		return
	}

	envFilePath := filepath.Join(cwd, "env.development")
	if !fileExists(envFilePath) {
		return
	}

	data, err := os.ReadFile(envFilePath)
	if err != nil {
		return
	}

	// Parse simple KEY=VALUE lines
	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)

		// Skip empty lines and comments
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// Look for export KEY=VALUE or KEY=VALUE
		if strings.HasPrefix(line, "export ") {
			line = strings.TrimPrefix(line, "export ")
		}

		// Split on first = sign
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		// Remove quotes if present
		value = strings.Trim(value, `"'`)

		// Expand $(pwd) to current directory
		value = strings.ReplaceAll(value, "$(pwd)", cwd)

		// Set the environment variable
		os.Setenv(key, value)
	}
}
