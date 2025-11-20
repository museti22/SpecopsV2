package config

// Config represents the project configuration
type Config struct {
	SpecOpsRoot     string          `json:"specops_root"`
	DefaultWorkflow string          `json:"default_workflow"`
	Project         ProjectConfig   `json:"project"`
	Preferences     Preferences     `json:"preferences"`
}

// ProjectConfig represents project-specific configuration
type ProjectConfig struct {
	Name string      `json:"name"`
	Type string      `json:"type"` // fullstack, api, microservice, cli
	Stack StackConfig `json:"stack"`
}

// StackConfig represents the technology stack
type StackConfig struct {
	Backend  string `json:"backend"`  // go, node, python, etc.
	Frontend string `json:"frontend"` // svelte, react, vue, etc.
	Database string `json:"database"` // postgresql, mysql, mongodb, etc.
}

// Preferences represents user preferences
type Preferences struct {
	AutoValidate       bool   `json:"auto_validate"`
	CheckpointInterval string `json:"checkpoint_interval"` // e.g., "5m"
}

// NewConfig creates a new config with default values
func NewConfig() *Config {
	return &Config{
		SpecOpsRoot:     "",
		DefaultWorkflow: "dev-story",
		Project: ProjectConfig{
			Name: "",
			Type: "fullstack",
			Stack: StackConfig{
				Backend:  "go",
				Frontend: "svelte",
				Database: "postgresql",
			},
		},
		Preferences: Preferences{
			AutoValidate:       true,
			CheckpointInterval: "5m",
		},
	}
}

// Validate validates the configuration
func (c *Config) Validate() error {
	if c.SpecOpsRoot == "" {
		return ErrMissingSpecOpsRoot
	}
	if c.Project.Name == "" {
		return ErrMissingProjectName
	}
	return nil
}
