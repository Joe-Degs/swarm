package worktree

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestIsGitRepo(t *testing.T) {
	t.Run("returns true for git repo", func(t *testing.T) {
		repo := setupTestRepo(t)
		if !IsGitRepo(repo) {
			t.Error("expected IsGitRepo to return true for git repo")
		}
	})

	t.Run("returns false for non-git directory", func(t *testing.T) {
		dir := t.TempDir()
		if IsGitRepo(dir) {
			t.Error("expected IsGitRepo to return false for non-git directory")
		}
	})
}

func TestGetCurrentBranch(t *testing.T) {
	repo := setupTestRepo(t)

	branch, err := GetCurrentBranch(repo)
	if err != nil {
		t.Fatalf("GetCurrentBranch failed: %v", err)
	}

	if branch != "main" && branch != "master" {
		t.Errorf("expected branch 'main' or 'master', got %q", branch)
	}
}

func TestAdd(t *testing.T) {
	tests := []struct {
		name      string
		alias     string
		branch    string
		wantErr   bool
		errSubstr string
	}{
		{
			name:    "valid alias and branch",
			alias:   "worker-1",
			branch:  "feature-test",
			wantErr: false,
		},
		{
			name:      "empty alias",
			alias:     "",
			branch:    "feature-test",
			wantErr:   true,
			errSubstr: "invalid alias",
		},
		{
			name:      "alias with slash",
			alias:     "worker/1",
			branch:    "feature-test",
			wantErr:   true,
			errSubstr: "invalid alias",
		},
		{
			name:      "alias with dotdot",
			alias:     "worker..1",
			branch:    "feature-test",
			wantErr:   true,
			errSubstr: "invalid alias",
		},
		{
			name:      "empty branch",
			alias:     "worker-1",
			branch:    "",
			wantErr:   true,
			errSubstr: "invalid branch",
		},
		{
			name:      "branch with space",
			alias:     "worker-1",
			branch:    "feature test",
			wantErr:   true,
			errSubstr: "invalid branch",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := setupTestRepo(t)

			path, err := Add(repo, tt.alias, tt.branch)

			if tt.wantErr {
				if err == nil {
					t.Error("expected error but got none")
				} else if tt.errSubstr != "" && !contains(err.Error(), tt.errSubstr) {
					t.Errorf("expected error containing %q, got %q", tt.errSubstr, err.Error())
				}
				return
			}

			if err != nil {
				t.Fatalf("Add failed: %v", err)
			}

			expectedPath := filepath.Join(repo, TreesDir, tt.alias)
			if path != expectedPath {
				t.Errorf("expected path %q, got %q", expectedPath, path)
			}

			if _, err := os.Stat(path); os.IsNotExist(err) {
				t.Error("worktree directory was not created")
			}

			gitignore, err := os.ReadFile(filepath.Join(repo, ".gitignore"))
			if err != nil {
				t.Fatalf("failed to read .gitignore: %v", err)
			}
			if !contains(string(gitignore), TreesDir) {
				t.Error(".gitignore does not contain .trees")
			}
		})
	}
}

func TestRemove(t *testing.T) {
	repo := setupTestRepo(t)

	path, err := Add(repo, "worker-1", "feature-remove")
	if err != nil {
		t.Fatalf("Add failed: %v", err)
	}

	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Fatal("worktree was not created")
	}

	if err := Remove(repo, path); err != nil {
		t.Fatalf("Remove failed: %v", err)
	}

	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Error("worktree directory still exists after Remove")
	}
}

func TestList(t *testing.T) {
	repo := setupTestRepo(t)

	initialList, err := List(repo)
	if err != nil {
		t.Fatalf("List failed: %v", err)
	}
	initialCount := len(initialList)

	_, err = Add(repo, "worker-1", "feature-list-1")
	if err != nil {
		t.Fatalf("Add failed: %v", err)
	}

	_, err = Add(repo, "worker-2", "feature-list-2")
	if err != nil {
		t.Fatalf("Add failed: %v", err)
	}

	worktrees, err := List(repo)
	if err != nil {
		t.Fatalf("List failed: %v", err)
	}

	expectedCount := initialCount + 2
	if len(worktrees) != expectedCount {
		t.Errorf("expected %d worktrees, got %d", expectedCount, len(worktrees))
	}

	foundBranches := make(map[string]bool)
	for _, wt := range worktrees {
		foundBranches[wt.Branch] = true
	}

	if !foundBranches["feature-list-1"] {
		t.Error("feature-list-1 branch not found in worktree list")
	}
	if !foundBranches["feature-list-2"] {
		t.Error("feature-list-2 branch not found in worktree list")
	}
}

func TestPrune(t *testing.T) {
	repo := setupTestRepo(t)

	path, err := Add(repo, "worker-prune", "feature-prune")
	if err != nil {
		t.Fatalf("Add failed: %v", err)
	}

	if err := os.RemoveAll(path); err != nil {
		t.Fatalf("failed to manually remove worktree dir: %v", err)
	}

	if err := Prune(repo); err != nil {
		t.Fatalf("Prune failed: %v", err)
	}
}

func setupTestRepo(t *testing.T) string {
	t.Helper()

	dir := t.TempDir()

	cmds := [][]string{
		{"git", "init"},
		{"git", "config", "user.email", "test@test.com"},
		{"git", "config", "user.name", "Test"},
		{"git", "commit", "--allow-empty", "-m", "initial commit"},
	}

	for _, args := range cmds {
		cmd := exec.Command(args[0], args[1:]...)
		cmd.Dir = dir
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("setup command %v failed: %v\n%s", args, err, output)
		}
	}

	return dir
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 ||
		(len(s) > 0 && len(substr) > 0 && searchSubstring(s, substr)))
}

func searchSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
