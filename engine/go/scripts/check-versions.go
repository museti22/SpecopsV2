//go:build ignore

package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/eonexus/specops-v2/engine/go/internal/domain/version"
	"github.com/eonexus/specops-v2/engine/go/internal/infrastructure/filesystem"
)

// ANSI color codes
const (
	ColorReset  = "\033[0m"
	ColorRed    = "\033[31m"
	ColorGreen  = "\033[32m"
	ColorYellow = "\033[33m"
	ColorBlue   = "\033[34m"
	ColorPurple = "\033[35m"
	ColorCyan   = "\033[36m"
	ColorWhite  = "\033[37m"
	ColorBold   = "\033[1m"
)

func main() {
	fmt.Println(ColorBold + ColorCyan + "╔═══════════════════════════════════════════════════════════╗" + ColorReset)
	fmt.Println(ColorBold + ColorCyan + "║     SpecOps v2 - Version Checker Integration Test        ║" + ColorReset)
	fmt.Println(ColorBold + ColorCyan + "╚═══════════════════════════════════════════════════════════╝" + ColorReset)
	fmt.Println()

	// Find SpecOps root
	specOpsRoot, err := findSpecOpsRoot()
	if err != nil {
		fmt.Printf("%s✗ Error: %v%s\n", ColorRed, err, ColorReset)
		os.Exit(1)
	}

	fmt.Printf("%s✓ SpecOps Root:%s %s\n", ColorGreen, ColorReset, specOpsRoot)
	fmt.Println()

	// Create version repository
	repo := filesystem.NewVersionRepository(specOpsRoot)

	// Step 1: Load official versions
	fmt.Printf("%s[1/3] Loading official versions from versions.toon...%s\n", ColorBlue, ColorReset)
	official, err := repo.LoadOfficial()
	if err != nil {
		fmt.Printf("%s✗ Failed to load official versions: %v%s\n", ColorRed, err, ColorReset)
		os.Exit(1)
	}

	fmt.Printf("%s✓ Loaded %d official versions%s\n", ColorGreen, len(official), ColorReset)
	fmt.Println()

	// Step 2: Check installed versions
	fmt.Printf("%s[2/3] Checking installed versions on your system...%s\n", ColorBlue, ColorReset)
	checks, err := repo.CheckInstalled()
	if err != nil {
		fmt.Printf("%s✗ Failed to check installed versions: %v%s\n", ColorRed, err, ColorReset)
		os.Exit(1)
	}

	fmt.Printf("%s✓ Checked %d technologies%s\n", ColorGreen, len(checks), ColorReset)
	fmt.Println()

	// Step 3: Display results
	fmt.Printf("%s[3/3] Version Check Results:%s\n", ColorBlue, ColorReset)
	fmt.Println(ColorBold + "────────────────────────────────────────────────────────────" + ColorReset)
	fmt.Printf("%-15s %-20s %-20s %s\n",
		ColorBold+"Technology"+ColorReset,
		ColorBold+"Official"+ColorReset,
		ColorBold+"Installed"+ColorReset,
		ColorBold+"Status"+ColorReset)
	fmt.Println("────────────────────────────────────────────────────────────")

	okCount := 0
	warningCount := 0
	errorCount := 0
	notInstalledCount := 0

	for _, check := range checks {
		var statusColor string
		var statusIcon string
		var statusText string

		switch check.Status {
		case version.VersionOK:
			statusColor = ColorGreen
			statusIcon = "✓"
			statusText = "OK"
			okCount++
		case version.VersionWarning:
			statusColor = ColorYellow
			statusIcon = "⚠"
			statusText = "Warning"
			warningCount++
		case version.VersionError:
			statusColor = ColorRed
			statusIcon = "✗"
			statusText = "Mismatch"
			errorCount++
		case version.VersionNotInstalled:
			statusColor = ColorRed
			statusIcon = "✗"
			statusText = "Not Installed"
			notInstalledCount++
		}

		fmt.Printf("%-15s %-20s %-20s %s%s %s%s\n",
			check.Name,
			check.Official,
			check.Installed,
			statusColor,
			statusIcon,
			statusText,
			ColorReset)
	}

	fmt.Println("────────────────────────────────────────────────────────────")

	// Summary
	fmt.Println()
	fmt.Printf("%s📊 Summary:%s\n", ColorBold+ColorPurple, ColorReset)
	fmt.Printf("   %s✓ OK:%s           %d\n", ColorGreen, ColorReset, okCount)
	fmt.Printf("   %s⚠ Warnings:%s     %d\n", ColorYellow, ColorReset, warningCount)
	fmt.Printf("   %s✗ Errors:%s       %d\n", ColorRed, ColorReset, errorCount)
	fmt.Printf("   %s✗ Not Installed:%s %d\n", ColorRed, ColorReset, notInstalledCount)
	fmt.Println()

	// Recommendations
	if errorCount > 0 || notInstalledCount > 0 {
		fmt.Printf("%s💡 Recommendations:%s\n", ColorBold+ColorYellow, ColorReset)
		for _, check := range checks {
			if check.Status == version.VersionNotInstalled {
				fmt.Printf("   • Install %s version %s\n", check.Name, check.Official)
			} else if check.Status == version.VersionError {
				fmt.Printf("   • Update %s from %s to %s\n", check.Name, check.Installed, check.Official)
			}
		}
		fmt.Println()
	}

	// Exit status
	if errorCount > 0 || notInstalledCount > 0 {
		fmt.Printf("%s✗ Some versions don't match official requirements%s\n", ColorRed+ColorBold, ColorReset)
		os.Exit(1)
	} else if warningCount > 0 {
		fmt.Printf("%s⚠ All required versions installed, but some have minor differences%s\n", ColorYellow+ColorBold, ColorReset)
		os.Exit(0)
	} else {
		fmt.Printf("%s✓ All versions match official requirements!%s\n", ColorGreen+ColorBold, ColorReset)
		os.Exit(0)
	}
}

// findSpecOpsRoot finds the SpecOps v2 root directory
func findSpecOpsRoot() (string, error) {
	// Try current directory first
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}

	// Walk up the directory tree looking for install/config/versions.toon
	dir := cwd
	for {
		versionsPath := filepath.Join(dir, "install", "config", "versions.toon")
		if _, err := os.Stat(versionsPath); err == nil {
			return dir, nil
		}

		// Move up one directory
		parent := filepath.Dir(dir)
		if parent == dir {
			// Reached root
			break
		}
		dir = parent
	}

	return "", fmt.Errorf("could not find SpecOps root (looking for install/config/versions.toon)")
}
