package templates

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strings"
)

// Versions holds all framework and tool versions
type Versions struct {
	// Backend
	Go         string
	Fiber      string
	GORM       string
	GoDockerTag string

	// Frontend
	Node           string
	Svelte         string
	SvelteKit      string
	Vite           string
	TailwindCSS    string
	NodeDockerTag  string

	// Database
	PostgreSQL         string
	Redis              string
	PostgreSQLDockerTag string

	// Infrastructure
	Docker string
	Nginx  string
	Alpine string

	// Tools
	Air string
}

// LoadVersions reads and parses install/config/versions.toon
func LoadVersions(filepath string) (*Versions, error) {
	file, err := os.Open(filepath)
	if err != nil {
		return nil, fmt.Errorf("failed to open versions file: %w", err)
	}
	defer file.Close()

	versions := &Versions{}
	scanner := bufio.NewScanner(file)

	// Regular expressions for parsing
	versionRegex := regexp.MustCompile(`^\s*version:\s*(.+)$`)
	dockerTagRegex := regexp.MustCompile(`^\s*docker_tag:\s*(.+)$`)

	var currentSection string

	for scanner.Scan() {
		line := scanner.Text()
		trimmed := strings.TrimSpace(line)

		// Skip empty lines and comments
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}

		// Detect sections
		if strings.HasPrefix(trimmed, "@") {
			currentSection = trimmed
			continue
		}

		// Parse framework entries
		if strings.HasSuffix(trimmed, ":") {
			framework := strings.TrimSuffix(trimmed, ":")

			// Read next line for version
			if scanner.Scan() {
				nextLine := scanner.Text()

				// Extract version
				if matches := versionRegex.FindStringSubmatch(nextLine); len(matches) > 1 {
					version := strings.TrimSpace(matches[1])
					setVersion(versions, framework, version)
				}

				// Check for docker_tag in following lines
				for scanner.Scan() {
					dockerLine := scanner.Text()
					if strings.TrimSpace(dockerLine) == "" || strings.HasSuffix(strings.TrimSpace(dockerLine), ":") {
						// End of this entry
						break
					}
					if matches := dockerTagRegex.FindStringSubmatch(dockerLine); len(matches) > 1 {
						dockerTag := strings.TrimSpace(matches[1])
						setDockerTag(versions, framework, dockerTag)
					}
				}
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading versions file: %w", err)
	}

	return versions, nil
}

// setVersion assigns version to appropriate field
func setVersion(v *Versions, framework, version string) {
	switch framework {
	case "go":
		v.Go = version
	case "fiber":
		v.Fiber = version
	case "gorm":
		v.GORM = version
	case "node":
		v.Node = version
	case "svelte":
		v.Svelte = version
	case "sveltekit":
		v.SvelteKit = version
	case "vite":
		v.Vite = version
	case "tailwindcss":
		v.TailwindCSS = version
	case "postgresql":
		v.PostgreSQL = version
	case "redis":
		v.Redis = version
	case "docker":
		v.Docker = version
	case "nginx":
		v.Nginx = version
	case "alpine":
		v.Alpine = version
	case "air":
		v.Air = version
	}
}

// setDockerTag assigns docker tag to appropriate field
func setDockerTag(v *Versions, framework, tag string) {
	switch framework {
	case "go":
		v.GoDockerTag = tag
	case "node":
		v.NodeDockerTag = tag
	case "postgresql":
		v.PostgreSQLDockerTag = tag
	}
}

// ToMap converts Versions struct to a map for template processing
func (v *Versions) ToMap() map[string]string {
	return map[string]string{
		// Backend
		"GO_VERSION":         v.Go,
		"FIBER_VERSION":      v.Fiber,
		"GORM_VERSION":       v.GORM,
		"GO_DOCKER_TAG":      v.GoDockerTag,

		// Frontend
		"NODE_VERSION":       v.Node,
		"SVELTE_VERSION":     v.Svelte,
		"SVELTEKIT_VERSION":  v.SvelteKit,
		"VITE_VERSION":       v.Vite,
		"TAILWIND_VERSION":   v.TailwindCSS,
		"NODE_DOCKER_TAG":    v.NodeDockerTag,

		// Database
		"POSTGRES_VERSION":   v.PostgreSQL,
		"REDIS_VERSION":      v.Redis,
		"POSTGRES_DOCKER_TAG": v.PostgreSQLDockerTag,

		// Infrastructure
		"DOCKER_VERSION":     v.Docker,
		"NGINX_VERSION":      v.Nginx,
		"ALPINE_VERSION":     v.Alpine,

		// Tools
		"AIR_VERSION":        v.Air,
	}
}
