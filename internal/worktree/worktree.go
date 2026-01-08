package worktree

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const TreesDir = ".trees"

type Worktree struct {
	Path   string
	Branch string
	Commit string
}

func Add(repoDir, alias, branch string) (string, error) {
	if alias == "" || strings.Contains(alias, "/") || strings.Contains(alias, "..") {
		return "", fmt.Errorf("invalid alias: must not be empty or contain '/' or '..'")
	}
	if branch == "" || strings.Contains(branch, " ") {
		return "", fmt.Errorf("invalid branch: must not be empty or contain spaces")
	}

	treesPath := filepath.Join(repoDir, TreesDir)
	if err := os.MkdirAll(treesPath, 0755); err != nil {
		return "", fmt.Errorf("create trees directory: %w", err)
	}

	worktreePath := filepath.Join(treesPath, alias)

	cmd := exec.Command("git", "worktree", "add", "-b", branch, worktreePath, "HEAD")
	cmd.Dir = repoDir
	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("git worktree add: %s: %w", strings.TrimSpace(string(output)), err)
	}

	if err := ensureGitignore(repoDir); err != nil {
		return worktreePath, fmt.Errorf("worktree created but failed to update .gitignore: %w", err)
	}

	return worktreePath, nil
}

func Remove(repoDir, worktreePath string) error {
	cmd := exec.Command("git", "worktree", "remove", worktreePath)
	cmd.Dir = repoDir
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("git worktree remove: %s: %w", strings.TrimSpace(string(output)), err)
	}
	return nil
}

func Prune(repoDir string) error {
	cmd := exec.Command("git", "worktree", "prune")
	cmd.Dir = repoDir
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("git worktree prune: %s: %w", strings.TrimSpace(string(output)), err)
	}
	return nil
}

func List(repoDir string) ([]Worktree, error) {
	cmd := exec.Command("git", "worktree", "list", "--porcelain")
	cmd.Dir = repoDir
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git worktree list: %w", err)
	}

	var worktrees []Worktree
	var current Worktree

	scanner := bufio.NewScanner(strings.NewReader(string(output)))
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			if current.Path != "" {
				worktrees = append(worktrees, current)
			}
			current = Worktree{}
			continue
		}

		if strings.HasPrefix(line, "worktree ") {
			current.Path = strings.TrimPrefix(line, "worktree ")
		} else if strings.HasPrefix(line, "HEAD ") {
			current.Commit = strings.TrimPrefix(line, "HEAD ")
		} else if strings.HasPrefix(line, "branch ") {
			branch := strings.TrimPrefix(line, "branch ")
			current.Branch = strings.TrimPrefix(branch, "refs/heads/")
		}
	}

	if current.Path != "" {
		worktrees = append(worktrees, current)
	}

	return worktrees, scanner.Err()
}

func MergeBranch(repoDir, branch, targetBranch string) error {
	originalBranch, err := GetCurrentBranch(repoDir)
	if err != nil {
		return fmt.Errorf("get current branch: %w", err)
	}

	cmd := exec.Command("git", "checkout", targetBranch)
	cmd.Dir = repoDir
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("checkout %s: %s: %w", targetBranch, strings.TrimSpace(string(output)), err)
	}

	cmd = exec.Command("git", "merge", branch, "--no-edit")
	cmd.Dir = repoDir
	if output, err := cmd.CombinedOutput(); err != nil {
		restoreCmd := exec.Command("git", "merge", "--abort")
		restoreCmd.Dir = repoDir
		restoreCmd.Run()
		restoreCmd = exec.Command("git", "checkout", originalBranch)
		restoreCmd.Dir = repoDir
		restoreCmd.Run()
		return fmt.Errorf("merge %s: %s: %w", branch, strings.TrimSpace(string(output)), err)
	}

	return nil
}

func DeleteBranch(repoDir, branch string) error {
	cmd := exec.Command("git", "branch", "-d", branch)
	cmd.Dir = repoDir
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("delete branch %s: %s: %w", branch, strings.TrimSpace(string(output)), err)
	}
	return nil
}

func IsGitRepo(dir string) bool {
	cmd := exec.Command("git", "rev-parse", "--git-dir")
	cmd.Dir = dir
	return cmd.Run() == nil
}

func GetCurrentBranch(repoDir string) (string, error) {
	cmd := exec.Command("git", "rev-parse", "--abbrev-ref", "HEAD")
	cmd.Dir = repoDir
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("get current branch: %w", err)
	}
	return strings.TrimSpace(string(output)), nil
}

func ensureGitignore(repoDir string) error {
	gitignorePath := filepath.Join(repoDir, ".gitignore")

	content, err := os.ReadFile(gitignorePath)
	if err != nil && !os.IsNotExist(err) {
		return err
	}

	lines := strings.Split(string(content), "\n")
	for _, line := range lines {
		if strings.TrimSpace(line) == TreesDir || strings.TrimSpace(line) == TreesDir+"/" {
			return nil
		}
	}

	f, err := os.OpenFile(gitignorePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer f.Close()

	if len(content) > 0 && !strings.HasSuffix(string(content), "\n") {
		f.WriteString("\n")
	}
	_, err = f.WriteString(TreesDir + "/\n")
	return err
}
