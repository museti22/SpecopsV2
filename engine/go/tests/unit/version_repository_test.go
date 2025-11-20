package unit

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/eonexus/specops-v2/engine/go/internal/domain/version"
	"github.com/eonexus/specops-v2/engine/go/internal/infrastructure/filesystem"
)

func TestVersionRepository_LoadOfficial(t *testing.T) {
	// Create a temporary specOpsRoot with test versions.toon
	tmpDir := t.TempDir()
	configDir := filepath.Join(tmpDir, "install", "config")
	os.MkdirAll(configDir, 0755)

	// Copy test fixture
	fixturesPath, _ := filepath.Abs("../../tests/fixtures")
	fixtureContent, err := os.ReadFile(filepath.Join(fixturesPath, "sample-versions.toon"))
	if err != nil {
		t.Fatalf("Failed to read fixture: %v", err)
	}

	versionsPath := filepath.Join(configDir, "versions.toon")
	if err := os.WriteFile(versionsPath, fixtureContent, 0644); err != nil {
		t.Fatalf("Failed to write test versions.toon: %v", err)
	}

	// Create repository
	repo := filesystem.NewVersionRepository(tmpDir)

	// Test LoadOfficial
	versions, err := repo.LoadOfficial()
	if err != nil {
		t.Fatalf("LoadOfficial() error = %v", err)
	}

	// Should load 8 technologies from fixture
	expectedCount := 8
	if len(versions) != expectedCount {
		t.Errorf("LoadOfficial() returned %d versions, want %d", len(versions), expectedCount)
	}

	// Test specific versions
	versionMap := make(map[string]version.Version)
	for _, v := range versions {
		versionMap[v.Name] = v
	}

	tests := []struct {
		name    string
		version string
		source  string
	}{
		{"go", "1.25.4", "https://go.dev/doc/devel/release"},
		{"node", "24.11.1", "https://nodejs.org/en/download"},
		{"postgresql", "17.2", "https://www.postgresql.org/support/versioning/"},
		{"vite", "6.0.7", "https://github.com/vitejs/vite/releases"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v, ok := versionMap[tt.name]
			if !ok {
				t.Errorf("Version %s not found", tt.name)
				return
			}
			if v.Version != tt.version {
				t.Errorf("Version %s = %v, want %v", tt.name, v.Version, tt.version)
			}
			if v.Source != tt.source {
				t.Errorf("Source %s = %v, want %v", tt.name, v.Source, tt.source)
			}
		})
	}
}

func TestVersionRepository_LoadOfficial_NotFound(t *testing.T) {
	tmpDir := t.TempDir()
	repo := filesystem.NewVersionRepository(tmpDir)

	_, err := repo.LoadOfficial()
	if err != version.ErrVersionsNotFound {
		t.Errorf("LoadOfficial() error = %v, want %v", err, version.ErrVersionsNotFound)
	}
}

func TestVersionRepository_Get(t *testing.T) {
	tmpDir := t.TempDir()
	configDir := filepath.Join(tmpDir, "install", "config")
	os.MkdirAll(configDir, 0755)

	fixturesPath, _ := filepath.Abs("../../tests/fixtures")
	fixtureContent, err := os.ReadFile(filepath.Join(fixturesPath, "sample-versions.toon"))
	if err != nil {
		t.Fatalf("Failed to read fixture: %v", err)
	}

	versionsPath := filepath.Join(configDir, "versions.toon")
	os.WriteFile(versionsPath, fixtureContent, 0644)

	repo := filesystem.NewVersionRepository(tmpDir)

	// Test Get existing version
	v, err := repo.Get("go")
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if v.Name != "go" {
		t.Errorf("Get(go).Name = %v, want go", v.Name)
	}
	if v.Version != "1.25.4" {
		t.Errorf("Get(go).Version = %v, want 1.25.4", v.Version)
	}

	// Test Get non-existent version
	_, err = repo.Get("nonexistent")
	if err == nil {
		t.Error("Get(nonexistent) should return error")
	}

	// Test Get case insensitive
	v, err = repo.Get("GO")
	if err != nil {
		t.Errorf("Get(GO) error = %v, should be case insensitive", err)
	}
	if v.Name != "go" {
		t.Errorf("Get(GO).Name = %v, want go", v.Name)
	}
}

func TestVersionRepository_CompareVersions(t *testing.T) {
	// Testing private method compareVersions indirectly through CheckInstalled
	// This test is skipped as it requires mocking system commands
	t.Skip("Testing private methods indirectly through CheckInstalled integration test")
}

func TestVersionRepository_NormalizeVersion(t *testing.T) {
	// These are private methods, so we test them indirectly through public methods
	// or accept that unit testing focuses on public API
	t.Skip("Testing private methods indirectly through public API")
}

func TestVersionRepository_ParseVersionFromOutput(t *testing.T) {
	// Testing private method parseVersionFromOutput indirectly through CheckInstalled
	// This test is skipped as it requires mocking system commands
	t.Skip("Testing private methods indirectly through CheckInstalled integration test")
}

func TestVersionRepository_CheckInstalled_Integration(t *testing.T) {
	// This is an integration test that requires actual system commands
	// Skip if we don't want to run integration tests
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	tmpDir := t.TempDir()
	configDir := filepath.Join(tmpDir, "install", "config")
	os.MkdirAll(configDir, 0755)

	// Create a minimal versions.toon with technologies we know exist on test system
	content := `@official_versions

@backend
go:
  version: 1.25.4
  source: https://go.dev/doc/devel/release
`
	versionsPath := filepath.Join(configDir, "versions.toon")
	os.WriteFile(versionsPath, []byte(content), 0644)

	repo := filesystem.NewVersionRepository(tmpDir)

	checks, err := repo.CheckInstalled()
	if err != nil {
		t.Fatalf("CheckInstalled() error = %v", err)
	}

	// Should have at least Go in the results
	if len(checks) == 0 {
		t.Error("CheckInstalled() returned no checks")
	}

	// Find Go in results
	var goCheck *version.VersionCheck
	for i := range checks {
		if checks[i].Name == "go" {
			goCheck = &checks[i]
			break
		}
	}

	if goCheck == nil {
		t.Fatal("Go version check not found in results")
	}

	// Installed version should not be "not-installed" (assuming Go is installed on test system)
	// NOTE: This test may fail if Go is not installed
	if goCheck.Installed == "" {
		t.Error("Go installed version is empty")
	}

	// Status should be set
	if goCheck.Status == "" {
		t.Error("Go status is empty")
	}
}
