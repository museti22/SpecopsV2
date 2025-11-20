package filesystem

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/eonexus/specops-v2/engine/go/internal/domain/config"
)

const (
	specopsDir  = ".specops"
	configFile  = "config.json"
)

// ConfigRepository implements config.Repository using the filesystem
type ConfigRepository struct {
	basePath string // Project directory (usually current directory)
}

// NewConfigRepository creates a new filesystem-based config repository
func NewConfigRepository(basePath string) *ConfigRepository {
	return &ConfigRepository{
		basePath: basePath,
	}
}

// configPath returns the full path to config.json
func (r *ConfigRepository) configPath() string {
	return filepath.Join(r.basePath, specopsDir, configFile)
}

// specopsPath returns the full path to .specops directory
func (r *ConfigRepository) specopsPath() string {
	return filepath.Join(r.basePath, specopsDir)
}

// Load loads the configuration from .specops/config.json
func (r *ConfigRepository) Load() (*config.Config, error) {
	path := r.configPath()

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, config.ErrConfigNotFound
		}
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg config.Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	return &cfg, nil
}

// Save saves the configuration to .specops/config.json
func (r *ConfigRepository) Save(cfg *config.Config) error {
	if err := cfg.Validate(); err != nil {
		return fmt.Errorf("invalid config: %w", err)
	}

	// Ensure .specops directory exists
	if err := os.MkdirAll(r.specopsPath(), 0755); err != nil {
		return fmt.Errorf("failed to create .specops directory: %w", err)
	}

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	path := r.configPath()
	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}

// Exists checks if config file exists
func (r *ConfigRepository) Exists() bool {
	_, err := os.Stat(r.configPath())
	return err == nil
}

// Init initializes a new config file
func (r *ConfigRepository) Init(cfg *config.Config) error {
	if r.Exists() {
		return fmt.Errorf("config file already exists")
	}

	return r.Save(cfg)
}
