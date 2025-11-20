package filesystem

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/eonexus/specops-v2/engine/go/internal/domain/version"
)

// versionCache stores cached version data with file monitoring
type versionCache struct {
	versions    []version.Version
	cachedAt    time.Time
	fileModTime time.Time
	mu          sync.RWMutex
}

// VersionRepository implements version.Repository using the filesystem
type VersionRepository struct {
	specOpsRoot string
	cache       *versionCache
	cacheTTL    time.Duration
}

// NewVersionRepository creates a new filesystem-based version repository
func NewVersionRepository(specOpsRoot string) *VersionRepository {
	return &VersionRepository{
		specOpsRoot: specOpsRoot,
		cache: &versionCache{
			versions: []version.Version{},
		},
		cacheTTL: 5 * time.Minute, // 5 minute cache TTL
	}
}

// versionsTOONPath returns the path to versions.toon
func (r *VersionRepository) versionsTOONPath() string {
	return filepath.Join(r.specOpsRoot, "install", "config", "versions.toon")
}

// LoadOfficial loads official versions from versions.toon (with caching)
func (r *VersionRepository) LoadOfficial() ([]version.Version, error) {
	path := r.versionsTOONPath()

	// Check if cache is valid
	r.cache.mu.RLock()
	cacheValid := r.isCacheValid(path)
	if cacheValid && len(r.cache.versions) > 0 {
		// Return cached copy
		cachedVersions := make([]version.Version, len(r.cache.versions))
		copy(cachedVersions, r.cache.versions)
		r.cache.mu.RUnlock()
		return cachedVersions, nil
	}
	r.cache.mu.RUnlock()

	// Cache invalid - reload from file
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, version.ErrVersionsNotFound
		}
		return nil, fmt.Errorf("failed to read versions.toon: %w", err)
	}

	// Get file modification time
	fileInfo, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("failed to stat versions.toon: %w", err)
	}

	// Parse TOON format
	versions, err := r.parseTOONVersions(string(data))
	if err != nil {
		return nil, err
	}

	// Update cache
	r.cache.mu.Lock()
	r.cache.versions = versions
	r.cache.cachedAt = time.Now()
	r.cache.fileModTime = fileInfo.ModTime()
	r.cache.mu.Unlock()

	return versions, nil
}

// isCacheValid checks if the cache is still valid (must be called with RLock held)
func (r *VersionRepository) isCacheValid(path string) bool {
	// Check TTL
	if time.Since(r.cache.cachedAt) > r.cacheTTL {
		return false
	}

	// Check file modification time
	fileInfo, err := os.Stat(path)
	if err != nil {
		return false
	}

	return fileInfo.ModTime().Equal(r.cache.fileModTime)
}

// parseTOONVersions parses versions from TOON format
func (r *VersionRepository) parseTOONVersions(content string) ([]version.Version, error) {
	var versions []version.Version

	lines := strings.Split(content, "\n")
	var currentTech string
	var currentVersion string
	var currentSource string

	for _, line := range lines {
		// Keep original line for indentation check
		originalLine := line
		line = strings.TrimSpace(line)

		// Skip empty lines and comments
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// Skip section headers starting with @
		if strings.HasPrefix(line, "@") {
			// Save previous technology before new section
			if currentTech != "" && currentVersion != "" {
				versions = append(versions, version.Version{
					Name:    currentTech,
					Version: currentVersion,
					Source:  currentSource,
				})
				currentTech = ""
				currentVersion = ""
				currentSource = ""
			}
			continue
		}

		// Check if line is a technology identifier (tech: at start of line, not indented deeply)
		// Tech identifiers are at the first level under @ sections
		if !strings.HasPrefix(originalLine, "  ") && strings.Contains(line, ":") {
			// This is "go:" or "node:" at first indentation level

			// Save previous technology if exists
			if currentTech != "" && currentVersion != "" {
				versions = append(versions, version.Version{
					Name:    currentTech,
					Version: currentVersion,
					Source:  currentSource,
				})
			}

			// Start new technology
			parts := strings.SplitN(line, ":", 2)
			currentTech = strings.TrimSpace(parts[0])
			currentVersion = ""
			currentSource = ""
			continue
		}

		// Parse version field (indented under tech)
		if strings.Contains(line, "version:") {
			parts := strings.SplitN(line, ":", 2)
			if len(parts) == 2 {
				currentVersion = strings.TrimSpace(parts[1])
			}
		}

		// Parse source field (indented under tech)
		if strings.Contains(line, "source:") {
			parts := strings.SplitN(line, ":", 2)
			if len(parts) == 2 {
				currentSource = strings.TrimSpace(parts[1])
			}
		}
	}

	// Save last technology
	if currentTech != "" && currentVersion != "" {
		versions = append(versions, version.Version{
			Name:    currentTech,
			Version: currentVersion,
			Source:  currentSource,
		})
	}

	return versions, nil
}

// CheckInstalled checks installed versions on the system
func (r *VersionRepository) CheckInstalled() ([]version.VersionCheck, error) {
	// Load official versions
	official, err := r.LoadOfficial()
	if err != nil {
		return nil, fmt.Errorf("failed to load official versions: %w", err)
	}

	var checks []version.VersionCheck

	// Check each technology
	for _, v := range official {
		installed := r.getInstalledVersion(v.Name)

		check := version.VersionCheck{
			Name:      v.Name,
			Official:  v.Version,
			Installed: installed,
			Status:    r.compareVersions(v.Version, installed),
		}

		checks = append(checks, check)
	}

	return checks, nil
}

// getInstalledVersion detects the installed version of a technology
func (r *VersionRepository) getInstalledVersion(tech string) string {
	tech = strings.ToLower(tech)

	var cmd *exec.Cmd

	switch tech {
	case "go":
		cmd = exec.Command("go", "version")
	case "node":
		cmd = exec.Command("node", "--version")
	case "postgresql", "postgres":
		cmd = exec.Command("psql", "--version")
	case "redis":
		cmd = exec.Command("redis-server", "--version")
	case "nginx":
		cmd = exec.Command("nginx", "-v")
	case "docker":
		cmd = exec.Command("docker", "--version")
	default:
		// Try npm package version for frontend tools
		if r.isFrontendTech(tech) {
			return r.getNpmPackageVersion(tech)
		}
		return "not-detected"
	}

	// Execute command
	output, err := cmd.CombinedOutput()
	if err != nil {
		return "not-installed"
	}

	// Parse version from output
	return r.parseVersionFromOutput(tech, string(output))
}

// isFrontendTech checks if a technology is a frontend tool
func (r *VersionRepository) isFrontendTech(tech string) bool {
	frontendTechs := []string{"svelte", "sveltekit", "vite", "tailwindcss", "react", "vue"}
	for _, ft := range frontendTechs {
		if strings.Contains(tech, ft) {
			return true
		}
	}
	return false
}

// getNpmPackageVersion gets version of an npm package
func (r *VersionRepository) getNpmPackageVersion(packageName string) string {
	// Try to get global version
	cmd := exec.Command("npm", "list", "-g", packageName, "--depth=0")
	output, err := cmd.CombinedOutput()
	if err == nil {
		version := r.parseVersionFromOutput(packageName, string(output))
		if version != "not-detected" {
			return version
		}
	}

	// Try local version
	cmd = exec.Command("npm", "list", packageName, "--depth=0")
	output, err = cmd.CombinedOutput()
	if err != nil {
		return "not-installed"
	}

	return r.parseVersionFromOutput(packageName, string(output))
}

// parseVersionFromOutput extracts version number from command output
func (r *VersionRepository) parseVersionFromOutput(tech, output string) string {
	tech = strings.ToLower(tech)

	// Common version patterns
	patterns := []string{
		`(\d+\.\d+\.\d+[\w\.\-]*)`,        // Standard semver: 1.25.4, 1.0.0-beta.3
		`version[:\s]+(\d+\.\d+\.\d+)`,    // "version: 1.25.4"
		`v(\d+\.\d+\.\d+)`,                 // "v1.25.4"
		`(\d+\.\d+)`,                       // Short version: 17.2, 8.2
	}

	// Tech-specific parsing
	switch tech {
	case "go":
		// "go version go1.25.4 windows/amd64"
		re := regexp.MustCompile(`go(\d+\.\d+\.\d+)`)
		if matches := re.FindStringSubmatch(output); len(matches) > 1 {
			return matches[1]
		}

	case "node":
		// "v24.11.1"
		re := regexp.MustCompile(`v(\d+\.\d+\.\d+)`)
		if matches := re.FindStringSubmatch(output); len(matches) > 1 {
			return matches[1]
		}

	case "postgresql", "postgres":
		// "psql (PostgreSQL) 17.2"
		re := regexp.MustCompile(`PostgreSQL[)]?\s+(\d+\.\d+)`)
		if matches := re.FindStringSubmatch(output); len(matches) > 1 {
			return matches[1]
		}

	case "redis":
		// "Redis server v=8.2.0"
		re := regexp.MustCompile(`v=(\d+\.\d+)`)
		if matches := re.FindStringSubmatch(output); len(matches) > 1 {
			return matches[1]
		}

	case "nginx":
		// "nginx version: nginx/1.27.3"
		re := regexp.MustCompile(`nginx/(\d+\.\d+\.\d+)`)
		if matches := re.FindStringSubmatch(output); len(matches) > 1 {
			return matches[1]
		}
	}

	// Try generic patterns
	for _, pattern := range patterns {
		re := regexp.MustCompile(pattern)
		if matches := re.FindStringSubmatch(output); len(matches) > 1 {
			return matches[1]
		}
	}

	return "not-detected"
}

// compareVersions compares installed version with official version
func (r *VersionRepository) compareVersions(official, installed string) version.VersionStatus {
	if installed == "not-installed" {
		return version.VersionNotInstalled
	}

	if installed == "not-detected" {
		return version.VersionWarning
	}

	// Normalize versions for comparison
	officialClean := r.normalizeVersion(official)
	installedClean := r.normalizeVersion(installed)

	if officialClean == installedClean {
		return version.VersionOK
	}

	// Check if major versions match (for compatibility)
	officialMajor := r.getMajorVersion(officialClean)
	installedMajor := r.getMajorVersion(installedClean)

	if officialMajor == installedMajor {
		return version.VersionWarning // Same major version, different minor/patch
	}

	return version.VersionError // Different major versions
}

// normalizeVersion removes non-numeric suffixes for comparison
func (r *VersionRepository) normalizeVersion(v string) string {
	// Remove beta, alpha, rc suffixes for base comparison
	v = strings.Split(v, "-")[0]
	v = strings.Split(v, "+")[0]
	return strings.TrimSpace(v)
}

// getMajorVersion extracts major version number
func (r *VersionRepository) getMajorVersion(v string) string {
	parts := strings.Split(v, ".")
	if len(parts) > 0 {
		return parts[0]
	}
	return v
}

// Get retrieves a specific version by name
func (r *VersionRepository) Get(name string) (*version.Version, error) {
	versions, err := r.LoadOfficial()
	if err != nil {
		return nil, err
	}

	for _, v := range versions {
		if strings.EqualFold(v.Name, name) {
			return &v, nil
		}
	}

	return nil, fmt.Errorf("version not found: %s", name)
}

// Sync synchronizes versions (wrapper for validate_versions.sh)
func (r *VersionRepository) Sync() error {
	// This will be implemented by script wrapper
	return fmt.Errorf("not implemented - use script wrapper")
}
