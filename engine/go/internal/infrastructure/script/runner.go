package script

import (
	"bytes"
	"os/exec"
	"path/filepath"
)

// Runner executes shell scripts
type Runner struct {
	specOpsRoot string
}

// NewRunner creates a new script runner
func NewRunner(specOpsRoot string) *Runner {
	return &Runner{
		specOpsRoot: specOpsRoot,
	}
}

// Result represents the result of a script execution
type Result struct {
	ExitCode int
	Stdout   string
	Stderr   string
	Success  bool
}

// RunValidateVersions executes validate-versions.sh
func (r *Runner) RunValidateVersions() (*Result, error) {
	scriptPath := filepath.Join(r.specOpsRoot, "scripts", "validate-versions.sh")
	return r.runScript(scriptPath)
}

// RunValidateKB executes validate-knowledge-base.sh
func (r *Runner) RunValidateKB() (*Result, error) {
	scriptPath := filepath.Join(r.specOpsRoot, "scripts", "validate-knowledge-base.sh")
	return r.runScript(scriptPath)
}

// runScript executes a shell script and returns the result
func (r *Runner) runScript(scriptPath string) (*Result, error) {
	var stdout, stderr bytes.Buffer

	cmd := exec.Command("bash", scriptPath)
	cmd.Dir = r.specOpsRoot
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()

	result := &Result{
		Stdout:  stdout.String(),
		Stderr:  stderr.String(),
		Success: err == nil,
	}

	if exitErr, ok := err.(*exec.ExitError); ok {
		result.ExitCode = exitErr.ExitCode()
	}

	return result, nil
}

// ParseVersionValidationResult parses the output of validate_versions.sh
func (r *Runner) ParseVersionValidationResult(result *Result) map[string]string {
	// TODO: Parse actual output from validate_versions.sh
	// For now, return empty map
	return make(map[string]string)
}

// ParseKBValidationResult parses the output of validate_kb.sh
func (r *Runner) ParseKBValidationResult(result *Result) []string {
	// TODO: Parse actual output from validate_kb.sh
	// For now, return empty slice
	return []string{}
}
