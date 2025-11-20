package config

import "errors"

var (
	// ErrConfigNotFound is returned when config file is not found
	ErrConfigNotFound = errors.New("config not found")

	// ErrInvalidConfig is returned when config is invalid
	ErrInvalidConfig = errors.New("invalid config")

	// ErrMissingSpecOpsRoot is returned when specops_root is not set
	ErrMissingSpecOpsRoot = errors.New("specops_root not set in config")

	// ErrMissingProjectName is returned when project name is not set
	ErrMissingProjectName = errors.New("project name not set in config")
)

// Repository defines the interface for config persistence
type Repository interface {
	// Load loads the configuration
	Load() (*Config, error)

	// Save saves the configuration
	Save(config *Config) error

	// Exists checks if config file exists
	Exists() bool

	// Init initializes a new config file
	Init(config *Config) error
}
