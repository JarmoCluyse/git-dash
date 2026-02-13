package config

import (
	"fmt"
	"os"
	"path/filepath"
)

// DefaultPath returns the default config file path
// Returns: ~/.config/git-dash/config.yaml
func DefaultPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".config", DefaultConfigDir, DefaultConfigFile)
}

// ResolvePath determines which config file to use
// Priority: 1. GIT_DASH_CONFIG env var, 2. env.development, 3. config.development.yaml, 4. Default path
func ResolvePath() string {
	// Priority 1: Environment variable (already set)
	if envPath := os.Getenv(EnvConfigPath); envPath != "" {
		return expandPath(envPath)
	}

	// Priority 2: Load from env.development file if it exists
	loadEnvDevelopment()

	// Check again if env var was set by env.development
	if envPath := os.Getenv(EnvConfigPath); envPath != "" {
		return expandPath(envPath)
	}

	// Priority 3: Check for local config.development.yaml
	cwd, err := os.Getwd()
	if err == nil {
		devConfigPath := filepath.Join(cwd, "config.development.yaml")
		if fileExists(devConfigPath) {
			return devConfigPath
		}
	}

	// Priority 4: Default location
	return DefaultPath()
}

// Load loads and parses the configuration file
// This is the public orchestrator that coordinates the loading process
func Load() (*Config, error) {
	path := ResolvePath()

	// If config doesn't exist, return default config (graceful fallback)
	if !fileExists(path) {
		return newDefaultConfig(), nil
	}

	// Read the config file
	data, err := readConfigFile(path)
	if err != nil {
		return nil, fmt.Errorf("load config from %s: %w", path, err)
	}

	// Parse YAML
	cfg, err := parseYAML(data)
	if err != nil {
		return nil, fmt.Errorf("parse config from %s: %w", path, err)
	}

	// Expand paths (~/... and $VAR/...)
	expandPaths(cfg)

	// Validate config
	if err := validate(cfg); err != nil {
		return nil, fmt.Errorf("validate config: %w", err)
	}

	return cfg, nil
}
