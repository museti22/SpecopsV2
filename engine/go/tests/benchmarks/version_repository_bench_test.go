package benchmarks

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/eonexus/specops-v2/engine/go/internal/infrastructure/filesystem"
)

// setupVersionRepository creates a test repository with fixtures
func setupVersionRepository(b *testing.B) (*filesystem.VersionRepository, string) {
	tmpDir := b.TempDir()
	configDir := filepath.Join(tmpDir, "install", "config")
	os.MkdirAll(configDir, 0755)

	// Copy test fixture
	fixturesPath, _ := filepath.Abs("../fixtures")
	fixtureContent, err := os.ReadFile(filepath.Join(fixturesPath, "sample-versions.toon"))
	if err != nil {
		b.Fatalf("Failed to read fixture: %v", err)
	}

	versionsPath := filepath.Join(configDir, "versions.toon")
	if err := os.WriteFile(versionsPath, fixtureContent, 0644); err != nil {
		b.Fatalf("Failed to write test versions.toon: %v", err)
	}

	repo := filesystem.NewVersionRepository(tmpDir)
	return repo, tmpDir
}

// BenchmarkVersionRepository_LoadOfficial benchmarks loading official versions
func BenchmarkVersionRepository_LoadOfficial(b *testing.B) {
	repo, _ := setupVersionRepository(b)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := repo.LoadOfficial()
		if err != nil {
			b.Fatalf("LoadOfficial() error = %v", err)
		}
	}
}

// BenchmarkVersionRepository_LoadOfficial_Memory benchmarks memory allocations
func BenchmarkVersionRepository_LoadOfficial_Memory(b *testing.B) {
	repo, _ := setupVersionRepository(b)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := repo.LoadOfficial()
		if err != nil {
			b.Fatalf("LoadOfficial() error = %v", err)
		}
	}
}

// BenchmarkVersionRepository_Get benchmarks getting a specific version
func BenchmarkVersionRepository_Get(b *testing.B) {
	repo, _ := setupVersionRepository(b)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := repo.Get("go")
		if err != nil {
			b.Fatalf("Get() error = %v", err)
		}
	}
}

// BenchmarkVersionRepository_Get_Memory benchmarks memory during Get
func BenchmarkVersionRepository_Get_Memory(b *testing.B) {
	repo, _ := setupVersionRepository(b)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := repo.Get("go")
		if err != nil {
			b.Fatalf("Get() error = %v", err)
		}
	}
}

// BenchmarkVersionRepository_GetCaseInsensitive benchmarks case-insensitive lookup
func BenchmarkVersionRepository_GetCaseInsensitive(b *testing.B) {
	repo, _ := setupVersionRepository(b)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := repo.Get("GO")
		if err != nil {
			b.Fatalf("Get() error = %v", err)
		}
	}
}

// BenchmarkVersionRepository_CheckInstalled benchmarks checking installed versions (integration)
func BenchmarkVersionRepository_CheckInstalled(b *testing.B) {
	if testing.Short() {
		b.Skip("Skipping integration benchmark in short mode")
	}

	repo, _ := setupVersionRepository(b)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := repo.CheckInstalled()
		if err != nil {
			b.Fatalf("CheckInstalled() error = %v", err)
		}
	}
}

// BenchmarkVersionRepository_CheckInstalled_Memory benchmarks memory during version checking
func BenchmarkVersionRepository_CheckInstalled_Memory(b *testing.B) {
	if testing.Short() {
		b.Skip("Skipping integration benchmark in short mode")
	}

	repo, _ := setupVersionRepository(b)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := repo.CheckInstalled()
		if err != nil {
			b.Fatalf("CheckInstalled() error = %v", err)
		}
	}
}

// BenchmarkVersionRepository_LoadLargeVersionsFile benchmarks loading many versions
func BenchmarkVersionRepository_LoadLargeVersionsFile(b *testing.B) {
	tmpDir := b.TempDir()
	configDir := filepath.Join(tmpDir, "install", "config")
	os.MkdirAll(configDir, 0755)

	// Create a large versions.toon with 100 technologies
	content := `@official_versions
description: Large version configuration for benchmarking

@backend
`

	for i := 1; i <= 50; i++ {
		content += fmt.Sprintf("tech%d:\n", i)
		content += fmt.Sprintf("  version: 1.0.%d\n", i)
		content += fmt.Sprintf("  source: https://example.com/tech%d\n\n", i)
	}

	content += "@frontend\n"
	for i := 51; i <= 100; i++ {
		content += fmt.Sprintf("tech%d:\n", i)
		content += fmt.Sprintf("  version: 2.0.%d\n", i-50)
		content += fmt.Sprintf("  source: https://example.com/tech%d\n\n", i)
	}

	versionsPath := filepath.Join(configDir, "versions.toon")
	os.WriteFile(versionsPath, []byte(content), 0644)

	repo := filesystem.NewVersionRepository(tmpDir)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := repo.LoadOfficial()
		if err != nil {
			b.Fatalf("LoadOfficial() error = %v", err)
		}
	}
}

// BenchmarkVersionRepository_VersionComparison benchmarks version string comparison
func BenchmarkVersionRepository_VersionComparison(b *testing.B) {
	testCases := []struct {
		installed string
		official  string
	}{
		{"1.25.4", "1.25.4"},
		{"1.25.3", "1.25.4"},
		{"1.24.0", "1.25.4"},
		{"2.0.0", "1.25.4"},
		{"24.11.1", "24.11.1"},
		{"24.10.0", "24.11.1"},
		{"17.2.0", "17.2"},
		{"17.1.5", "17.2"},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for _, tc := range testCases {
			_ = compareVersions(tc.installed, tc.official)
		}
	}
}

// Helper function for version comparison benchmark
func compareVersions(installed, official string) int {
	// Simplified version comparison (in real code this uses the actual implementation)
	if installed == official {
		return 0
	}
	if installed < official {
		return -1
	}
	return 1
}

// BenchmarkVersionRepository_ParseVersionOutput benchmarks parsing version command output
func BenchmarkVersionRepository_ParseVersionOutput(b *testing.B) {
	testOutputs := []string{
		"go version go1.25.4 windows/amd64",
		"v24.11.1",
		"node --version\nv24.11.1",
		"postgres (PostgreSQL) 17.2",
		"Redis server v=8.2 sha=00000000:0 malloc=jemalloc-5.3.0",
		"Docker version 25.0.3, build 4debf41",
		"nginx version: nginx/1.27.3",
		"Python 3.12.1",
		"rustc 1.75.0 (82e1608df 2023-12-21)",
		"npm 10.4.0",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for _, output := range testOutputs {
			_ = parseVersionFromOutput(output)
		}
	}
}

// Helper function for parsing version output benchmark
func parseVersionFromOutput(output string) string {
	// Simplified parsing (in real code this uses regex or more sophisticated parsing)
	// This is just for benchmarking purposes
	for i := 0; i < len(output); i++ {
		if output[i] >= '0' && output[i] <= '9' {
			start := i
			for i < len(output) && (output[i] >= '0' && output[i] <= '9' || output[i] == '.') {
				i++
			}
			return output[start:i]
		}
	}
	return ""
}

// BenchmarkVersionRepository_NormalizeVersion benchmarks version normalization
func BenchmarkVersionRepository_NormalizeVersion(b *testing.B) {
	testVersions := []string{
		"v1.25.4",
		"1.25.4",
		"go1.25.4",
		"version 1.25.4",
		"v24.11.1",
		"24.11.1",
		"17.2.0",
		"17.2",
		"8.2.1",
		"v8.2.1",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for _, ver := range testVersions {
			_ = normalizeVersion(ver)
		}
	}
}

// Helper function for version normalization benchmark
func normalizeVersion(version string) string {
	// Remove common prefixes
	normalized := version
	if len(normalized) > 0 && normalized[0] == 'v' {
		normalized = normalized[1:]
	}
	return normalized
}

// BenchmarkVersionRepository_LoadOfficial_Parallel benchmarks parallel loading
func BenchmarkVersionRepository_LoadOfficial_Parallel(b *testing.B) {
	tmpDir := b.TempDir()
	configDir := filepath.Join(tmpDir, "install", "config")
	os.MkdirAll(configDir, 0755)

	fixturesPath, _ := filepath.Abs("../fixtures")
	fixtureContent, err := os.ReadFile(filepath.Join(fixturesPath, "sample-versions.toon"))
	if err != nil {
		b.Fatalf("Failed to read fixture: %v", err)
	}

	versionsPath := filepath.Join(configDir, "versions.toon")
	os.WriteFile(versionsPath, fixtureContent, 0644)

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		repo := filesystem.NewVersionRepository(tmpDir)
		for pb.Next() {
			_, err := repo.LoadOfficial()
			if err != nil {
				b.Fatalf("LoadOfficial() error = %v", err)
			}
		}
	})
}

// BenchmarkVersionRepository_FileRead benchmarks just the file reading part
func BenchmarkVersionRepository_FileRead(b *testing.B) {
	tmpDir := b.TempDir()
	configDir := filepath.Join(tmpDir, "install", "config")
	os.MkdirAll(configDir, 0755)

	fixturesPath, _ := filepath.Abs("../fixtures")
	fixtureContent, err := os.ReadFile(filepath.Join(fixturesPath, "sample-versions.toon"))
	if err != nil {
		b.Fatalf("Failed to read fixture: %v", err)
	}

	versionsPath := filepath.Join(configDir, "versions.toon")
	os.WriteFile(versionsPath, fixtureContent, 0644)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := os.ReadFile(versionsPath)
		if err != nil {
			b.Fatalf("ReadFile() error = %v", err)
		}
	}
}
