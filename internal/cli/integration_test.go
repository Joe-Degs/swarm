//go:build integration

package cli

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestIntegration_FullFlow(t *testing.T) {
	if !tmuxAvailable() {
		t.Skip("tmux not available")
	}

	binary := buildBinary(t)
	sessionName := "test-integration-" + randomSuffix()

	t.Cleanup(func() {
		run(t, binary, "destroy", sessionName, "--force")
		exec.Command("tmux", "kill-session", "-t", "swarm-"+sessionName[:16]).Run()
	})

	t.Run("init creates session", func(t *testing.T) {
		output := run(t, binary, "init", sessionName)

		if !strings.Contains(output, "Session created") {
			t.Errorf("expected 'Session created' in output, got: %s", output)
		}
		if !strings.Contains(output, sessionName) {
			t.Errorf("expected session name in output, got: %s", output)
		}
	})

	t.Run("list shows session", func(t *testing.T) {
		output := run(t, binary, "list")

		if !strings.Contains(output, sessionName) {
			t.Errorf("expected session %q in list output, got: %s", sessionName, output)
		}
		if !strings.Contains(output, "active") {
			t.Errorf("expected 'active' status in output, got: %s", output)
		}
	})

	t.Run("status shows details", func(t *testing.T) {
		output := run(t, binary, "status", sessionName)

		if !strings.Contains(output, "Session:") {
			t.Errorf("expected 'Session:' in status output, got: %s", output)
		}
		if !strings.Contains(output, "master") {
			t.Errorf("expected 'master' agent in status output, got: %s", output)
		}
		if !strings.Contains(output, "Agents (1)") {
			t.Errorf("expected 'Agents (1)' in status output, got: %s", output)
		}
	})

	t.Run("destroy cleans up", func(t *testing.T) {
		output := run(t, binary, "destroy", sessionName, "--force")

		if !strings.Contains(output, "destroyed") {
			t.Errorf("expected 'destroyed' in output, got: %s", output)
		}

		listOutput := run(t, binary, "list")
		if strings.Contains(listOutput, sessionName) && strings.Contains(listOutput, "active") {
			t.Errorf("session should not be active after destroy, got: %s", listOutput)
		}
	})
}

func TestIntegration_InitWithDir(t *testing.T) {
	if !tmuxAvailable() {
		t.Skip("tmux not available")
	}

	binary := buildBinary(t)
	sessionName := "test-dir-" + randomSuffix()
	tmpDir := t.TempDir()

	t.Cleanup(func() {
		run(t, binary, "destroy", sessionName, "--force")
	})

	output := run(t, binary, "init", sessionName, "--dir", tmpDir)

	if !strings.Contains(output, tmpDir) {
		t.Errorf("expected working dir %q in output, got: %s", tmpDir, output)
	}

	statusOutput := run(t, binary, "status", sessionName)
	if !strings.Contains(statusOutput, tmpDir) {
		t.Errorf("expected working dir in status, got: %s", statusOutput)
	}
}

func TestIntegration_InitDuplicate(t *testing.T) {
	if !tmuxAvailable() {
		t.Skip("tmux not available")
	}

	binary := buildBinary(t)
	sessionName := "test-dup-" + randomSuffix()

	t.Cleanup(func() {
		run(t, binary, "destroy", sessionName, "--force")
	})

	run(t, binary, "init", sessionName)

	output, err := runWithError(binary, "init", sessionName)
	if err == nil {
		t.Error("expected error when creating duplicate session")
	}
	if !strings.Contains(output, "already exists") {
		t.Errorf("expected 'already exists' error, got: %s", output)
	}
}

func TestIntegration_ResumeFlow(t *testing.T) {
	if !tmuxAvailable() {
		t.Skip("tmux not available")
	}

	binary := buildBinary(t)
	sessionName := "test-resume-" + randomSuffix()

	t.Cleanup(func() {
		run(t, binary, "destroy", sessionName, "--force")
	})

	run(t, binary, "init", sessionName)

	run(t, binary, "destroy", sessionName, "--force")

	output, err := runWithError(binary, "resume", sessionName)
	if err == nil {
		t.Error("expected error when resuming destroyed session")
	}
	if !strings.Contains(output, "destroyed") {
		t.Errorf("expected 'destroyed' in error message, got: %s", output)
	}
}

func TestIntegration_TmuxSessionCreated(t *testing.T) {
	if !tmuxAvailable() {
		t.Skip("tmux not available")
	}

	binary := buildBinary(t)
	sessionName := "test-tmux-" + randomSuffix()

	t.Cleanup(func() {
		run(t, binary, "destroy", sessionName, "--force")
	})

	run(t, binary, "init", sessionName)

	cmd := exec.Command("tmux", "list-sessions", "-F", "#{session_name}")
	output, err := cmd.Output()
	if err != nil {
		t.Fatalf("failed to list tmux sessions: %v", err)
	}

	found := false
	for _, line := range strings.Split(string(output), "\n") {
		if strings.HasPrefix(line, "swarm-") {
			found = true
			break
		}
	}

	if !found {
		t.Errorf("expected tmux session starting with 'swarm-', got sessions: %s", output)
	}
}

func tmuxAvailable() bool {
	cmd := exec.Command("tmux", "-V")
	return cmd.Run() == nil
}

func buildBinary(t *testing.T) string {
	t.Helper()

	tmpDir := t.TempDir()
	binary := filepath.Join(tmpDir, "swarm")

	cmd := exec.Command("go", "build", "-o", binary, "../../cmd/swarm")
	cmd.Dir = filepath.Join(getModuleRoot(t), "internal", "cli")
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("failed to build binary: %v\n%s", err, output)
	}

	return binary
}

func getModuleRoot(t *testing.T) string {
	t.Helper()

	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("failed to get working directory: %v", err)
	}

	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("could not find module root")
		}
		dir = parent
	}
}

func run(t *testing.T, binary string, args ...string) string {
	t.Helper()

	output, err := runWithError(binary, args...)
	if err != nil {
		t.Fatalf("command failed: %v\noutput: %s", err, output)
	}
	return output
}

func runWithError(binary string, args ...string) (string, error) {
	cmd := exec.Command(binary, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	return stdout.String() + stderr.String(), err
}

func randomSuffix() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
}
