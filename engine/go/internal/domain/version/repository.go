package version

import "errors"

var (
	// ErrVersionsNotFound is returned when versions.toon is not found
	ErrVersionsNotFound = errors.New("versions.toon not found")

	// ErrInvalidVersionFormat is returned when version format is invalid
	ErrInvalidVersionFormat = errors.New("invalid version format")
)

// Repository defines the interface for version management
type Repository interface {
	// LoadOfficial loads official versions from versions.toon
	LoadOfficial() ([]Version, error)

	// CheckInstalled checks installed versions on the system
	CheckInstalled() ([]VersionCheck, error)

	// Get retrieves a specific version by name
	Get(name string) (*Version, error)

	// Sync synchronizes versions (wrapper for validate_versions.sh)
	Sync() error
}
