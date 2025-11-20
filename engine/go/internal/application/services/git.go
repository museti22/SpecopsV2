package services

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"
)

// GitService automates helper git workflows for stories.
type GitService struct {
	projectDir string
}

// NewGitService creates a GitService anchored to the current project directory.
func NewGitService(projectDir string) *GitService {
	return &GitService{
		projectDir: projectDir,
	}
}

// StartFeatureBranch prepares a feature branch for a story.
// When apply is true the git commands are executed; otherwise only the plan is returned.
func (s *GitService) StartFeatureBranch(storyID, baseBranch string, apply bool, force bool) (string, []string, error) {
	if strings.TrimSpace(storyID) == "" {
		return "", nil, fmt.Errorf("story ID is required")
	}
	if baseBranch == "" {
		baseBranch = "develop"
	}

	branchName := fmt.Sprintf("feature/%s", sanitizeStoryID(storyID))
	plan := []string{
		fmt.Sprintf("git checkout %s", baseBranch),
		"git pull --ff-only",
		fmt.Sprintf("git checkout -b %s", branchName),
	}

	if !apply {
		return branchName, plan, nil
	}

	if !force {
		if err := s.ensureCleanWorktree(); err != nil {
			return "", nil, err
		}
	}

	if err := s.runGit("checkout", baseBranch); err != nil {
		return "", nil, err
	}
	if err := s.runGit("pull", "--ff-only"); err != nil {
		return "", nil, err
	}
	if err := s.runGit("checkout", "-b", branchName); err != nil {
		return "", nil, err
	}

	return branchName, plan, nil
}

// FinishFeatureBranch merges a story feature branch back into the target branch.
// When apply is true the git commands are executed; otherwise only the plan is returned.
func (s *GitService) FinishFeatureBranch(storyID, targetBranch string, apply bool, push bool, deleteBranch bool) (string, []string, error) {
	if strings.TrimSpace(storyID) == "" {
		return "", nil, fmt.Errorf("story ID is required")
	}
	if targetBranch == "" {
		targetBranch = "develop"
	}

	branchName := fmt.Sprintf("feature/%s", sanitizeStoryID(storyID))
	plan := []string{
		fmt.Sprintf("git checkout %s", branchName),
		"git pull --ff-only",
		fmt.Sprintf("git checkout %s", targetBranch),
		"git pull --ff-only",
		fmt.Sprintf("git merge --no-ff %s", branchName),
	}
	if push {
		plan = append(plan, fmt.Sprintf("git push origin %s", targetBranch))
	}
	if deleteBranch {
		plan = append(plan,
			fmt.Sprintf("git branch -d %s", branchName),
		)
	}

	if !apply {
		return branchName, plan, nil
	}

	if err := s.ensureBranchExists(branchName); err != nil {
		return "", nil, err
	}

	if err := s.runGit("checkout", branchName); err != nil {
		return "", nil, err
	}
	if err := s.runGit("pull", "--ff-only"); err != nil {
		return "", nil, err
	}
	if err := s.runGit("checkout", targetBranch); err != nil {
		return "", nil, err
	}
	if err := s.runGit("pull", "--ff-only"); err != nil {
		return "", nil, err
	}
	if err := s.runGit("merge", "--no-ff", branchName); err != nil {
		return "", nil, err
	}
	if push {
		if err := s.runGit("push", "origin", targetBranch); err != nil {
			return "", nil, err
		}
	}
	if deleteBranch {
		if err := s.runGit("branch", "-d", branchName); err != nil {
			return "", nil, err
		}
	}

	return branchName, plan, nil
}

func (s *GitService) ensureCleanWorktree() error {
	output, err := s.runGitOutput("status", "--porcelain")
	if err != nil {
		return err
	}
	if strings.TrimSpace(output) != "" {
		return fmt.Errorf("working tree has uncommitted changes; commit/stash or use --force")
	}
	return nil
}

func (s *GitService) ensureBranchExists(branch string) error {
	if _, err := s.runGitOutput("show-ref", "--verify", "--quiet", "refs/heads/"+branch); err != nil {
		return fmt.Errorf("branch %s does not exist locally", branch)
	}
	return nil
}

func (s *GitService) runGit(args ...string) error {
	cmd := exec.Command("git", args...)
	cmd.Dir = s.projectDir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	return cmd.Run()
}

func (s *GitService) runGitOutput(args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = s.projectDir
	var stdout bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stdout
	err := cmd.Run()
	return stdout.String(), err
}

var branchSanitizer = regexp.MustCompile(`[^a-z0-9\-]+`)

func sanitizeStoryID(id string) string {
	normalized := strings.ToLower(strings.TrimSpace(id))
	normalized = strings.ReplaceAll(normalized, "_", "-")
	normalized = strings.ReplaceAll(normalized, "/", "-")
	normalized = strings.ReplaceAll(normalized, " ", "-")
	normalized = branchSanitizer.ReplaceAllString(normalized, "-")
	normalized = strings.Trim(normalized, "-")
	if normalized == "" {
		return "story"
	}
	return normalized
}
