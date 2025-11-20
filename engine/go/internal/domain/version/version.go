package version

// Version represents an official technology version from versions.toon
type Version struct {
	Name    string `yaml:"name"`    // e.g., "Go", "Node.js", "PostgreSQL"
	Version string `yaml:"version"` // e.g., "1.25.4", "24.11.1"
	Source  string `yaml:"source"`  // URL to official source
	Notes   string `yaml:"notes"`   // Additional notes
}

// VersionCheck represents the result of checking an installed version
type VersionCheck struct {
	Name      string
	Official  string // Official version from versions.toon
	Installed string // Installed version (if detected)
	Status    VersionStatus
}

// VersionStatus represents the status of a version check
type VersionStatus string

const (
	// VersionOK means installed version matches official version
	VersionOK VersionStatus = "OK"

	// VersionWarning means installed version is different but compatible
	VersionWarning VersionStatus = "Warning"

	// VersionError means installed version is incompatible
	VersionError VersionStatus = "Error"

	// VersionNotInstalled means the technology is not installed
	VersionNotInstalled VersionStatus = "NotInstalled"
)

// String returns a string representation of VersionStatus
func (vs VersionStatus) String() string {
	return string(vs)
}

// Icon returns a visual icon for the status
func (vs VersionStatus) Icon() string {
	switch vs {
	case VersionOK:
		return "✅"
	case VersionWarning:
		return "⚠️"
	case VersionError:
		return "❌"
	case VersionNotInstalled:
		return "❌"
	default:
		return "?"
	}
}
