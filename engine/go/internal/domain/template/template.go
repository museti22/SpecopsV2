package template

// Template represents a project template
type Template struct {
	ID          string
	Name        string
	Description string
	Type        string // fullstack, api, microservice, cli
	FilePath    string
	Variables   []Variable
}

// Variable represents a template variable that needs to be filled
type Variable struct {
	Name        string
	Description string
	Default     string
	Required    bool
}

// TemplateOptions represents options for template generation
type TemplateOptions struct {
	TemplateName string
	ProjectName  string
	Stack        StackOptions
	Features     []string
	OutputDir    string
	Variables    map[string]string
}

// StackOptions represents technology stack options
type StackOptions struct {
	Backend  string
	Frontend string
	Database string
}

// GeneratedProject represents a generated project from a template
type GeneratedProject struct {
	Name      string
	Path      string
	Files     []GeneratedFile
	Config    interface{} // Project-specific config
}

// GeneratedFile represents a file generated from a template
type GeneratedFile struct {
	Path    string
	Content string
}
