package config

const (
	// EnvConfigPath is the environment variable for config file override
	EnvConfigPath = "GIT_DASH_CONFIG"

	// DefaultConfigDir is the directory name under user's config directory
	DefaultConfigDir = "git-dash"

	// DefaultConfigFile is the default config filename
	DefaultConfigFile = "config.yaml"
)

// Config represents the application configuration
type Config struct {
	// RepositoryPaths is the list of git repository paths to monitor
	RepositoryPaths []string `yaml:"repository_paths"`
}

// newDefaultConfig returns a config with sensible defaults
func newDefaultConfig() *Config {
	return &Config{
		RepositoryPaths: []string{},
	}
}
