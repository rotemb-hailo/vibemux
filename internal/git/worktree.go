// Package git provides git worktree management utilities.
package git

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// WorktreeInfo represents information about a git worktree.
type WorktreeInfo struct {
	Path   string
	Branch string
	IsMain bool
}

// IsGitRepo checks if the given path is inside a git repository.
func IsGitRepo(path string) bool {
	cmd := exec.Command("git", "-C", path, "rev-parse", "--is-inside-work-tree")
	out, err := cmd.Output()
	return err == nil && strings.TrimSpace(string(out)) == "true"
}

// CurrentBranch returns the current branch name for the given path.
func CurrentBranch(path string) string {
	cmd := exec.Command("git", "-C", path, "rev-parse", "--abbrev-ref", "HEAD")
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// ListWorktrees returns all worktrees for the repository at repoPath.
func ListWorktrees(repoPath string) ([]WorktreeInfo, error) {
	cmd := exec.Command("git", "-C", repoPath, "worktree", "list", "--porcelain")
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git worktree list: %w", err)
	}

	var worktrees []WorktreeInfo
	var current WorktreeInfo
	scanner := bufio.NewScanner(strings.NewReader(string(out)))

	for scanner.Scan() {
		line := scanner.Text()
		switch {
		case strings.HasPrefix(line, "worktree "):
			if current.Path != "" {
				worktrees = append(worktrees, current)
			}
			current = WorktreeInfo{Path: strings.TrimPrefix(line, "worktree ")}
		case strings.HasPrefix(line, "branch "):
			ref := strings.TrimPrefix(line, "branch ")
			// Strip refs/heads/ prefix
			current.Branch = strings.TrimPrefix(ref, "refs/heads/")
		case line == "bare":
			current.IsMain = true
		case line == "":
			if current.Path != "" {
				worktrees = append(worktrees, current)
				current = WorktreeInfo{}
			}
		}
	}
	if current.Path != "" {
		worktrees = append(worktrees, current)
	}

	// Mark the first worktree as main (it's the main working tree)
	if len(worktrees) > 0 {
		worktrees[0].IsMain = true
	}

	return worktrees, nil
}

// AddWorktree creates a new worktree at the given path for the given branch.
// If the branch doesn't exist, it creates a new one.
func AddWorktree(repoPath, worktreePath, branch string) error {
	// Ensure parent directory exists
	if err := os.MkdirAll(filepath.Dir(worktreePath), 0755); err != nil {
		return fmt.Errorf("create worktree parent dir: %w", err)
	}

	// Try to add worktree for existing branch first
	cmd := exec.Command("git", "-C", repoPath, "worktree", "add", worktreePath, branch)
	if err := cmd.Run(); err != nil {
		// Branch doesn't exist, create new branch
		cmd = exec.Command("git", "-C", repoPath, "worktree", "add", "-b", branch, worktreePath)
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("git worktree add: %w", err)
		}
	}
	return nil
}

// RemoveWorktree removes a worktree at the given path.
func RemoveWorktree(repoPath, worktreePath string) error {
	cmd := exec.Command("git", "-C", repoPath, "worktree", "remove", worktreePath)
	if err := cmd.Run(); err != nil {
		// Try force remove
		cmd = exec.Command("git", "-C", repoPath, "worktree", "remove", "--force", worktreePath)
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("git worktree remove: %w", err)
		}
	}
	return nil
}

// ListBranches returns all branch names for the repository.
func ListBranches(repoPath string) ([]string, error) {
	cmd := exec.Command("git", "-C", repoPath, "branch", "--format=%(refname:short)")
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git branch: %w", err)
	}

	var branches []string
	scanner := bufio.NewScanner(strings.NewReader(string(out)))
	for scanner.Scan() {
		branch := strings.TrimSpace(scanner.Text())
		if branch != "" {
			branches = append(branches, branch)
		}
	}
	return branches, nil
}

// DefaultWorktreePath returns the conventional worktree path for a branch.
// Convention: <parent>/<project>-worktrees/<branch>
func DefaultWorktreePath(repoPath, branch string) string {
	parent := filepath.Dir(repoPath)
	base := filepath.Base(repoPath)
	// Sanitize branch name for filesystem (replace / with -)
	safeBranch := strings.ReplaceAll(branch, "/", "-")
	return filepath.Join(parent, base+"-worktrees", safeBranch)
}
