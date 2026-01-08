//go:build integration

package tmux

import (
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestIsPaneAlive(t *testing.T) {
	if !tmuxAvailable() {
		t.Skip("tmux not available")
	}

	mgr, err := New()
	if err != nil {
		t.Fatalf("failed to create manager: %v", err)
	}

	sessionName := "test-pane-alive-" + randomSuffix()
	session, err := mgr.CreateSession(sessionName, "")
	if err != nil {
		t.Fatalf("failed to create session: %v", err)
	}
	defer mgr.KillSession(sessionName)

	panes, err := mgr.ListPanes(session)
	if err != nil {
		t.Fatalf("failed to list panes: %v", err)
	}
	if len(panes) == 0 {
		t.Fatal("session has no panes")
	}

	paneID := panes[0].Id

	t.Run("returns true for alive pane", func(t *testing.T) {
		if !mgr.IsPaneAlive(paneID) {
			t.Error("expected IsPaneAlive to return true for existing pane")
		}
	})

	t.Run("returns false for non-existent pane", func(t *testing.T) {
		if mgr.IsPaneAlive("%99999") {
			t.Error("expected IsPaneAlive to return false for non-existent pane")
		}
	})
}

func TestGetPaneCommand(t *testing.T) {
	if !tmuxAvailable() {
		t.Skip("tmux not available")
	}

	mgr, err := New()
	if err != nil {
		t.Fatalf("failed to create manager: %v", err)
	}

	sessionName := "test-pane-cmd-" + randomSuffix()
	session, err := mgr.CreateSession(sessionName, "")
	if err != nil {
		t.Fatalf("failed to create session: %v", err)
	}
	defer mgr.KillSession(sessionName)

	panes, err := mgr.ListPanes(session)
	if err != nil {
		t.Fatalf("failed to list panes: %v", err)
	}
	if len(panes) == 0 {
		t.Fatal("session has no panes")
	}

	paneID := panes[0].Id

	t.Run("returns command for pane", func(t *testing.T) {
		cmd, err := mgr.GetPaneCommand(paneID)
		if err != nil {
			t.Fatalf("GetPaneCommand failed: %v", err)
		}
		if cmd == "" {
			t.Error("expected non-empty command")
		}
	})

	t.Run("returns empty for non-existent pane", func(t *testing.T) {
		cmd, err := mgr.GetPaneCommand("%99999")
		if err != nil {
			t.Fatalf("GetPaneCommand failed: %v", err)
		}
		if cmd != "" {
			t.Errorf("expected empty command for non-existent pane, got %q", cmd)
		}
	})
}

func TestIsClaudeRunning(t *testing.T) {
	if !tmuxAvailable() {
		t.Skip("tmux not available")
	}

	mgr, err := New()
	if err != nil {
		t.Fatalf("failed to create manager: %v", err)
	}

	sessionName := "test-claude-" + randomSuffix()
	session, err := mgr.CreateSession(sessionName, "")
	if err != nil {
		t.Fatalf("failed to create session: %v", err)
	}
	defer mgr.KillSession(sessionName)

	panes, err := mgr.ListPanes(session)
	if err != nil {
		t.Fatalf("failed to list panes: %v", err)
	}
	if len(panes) == 0 {
		t.Fatal("session has no panes")
	}

	paneID := panes[0].Id

	t.Run("returns false for shell pane", func(t *testing.T) {
		if mgr.IsClaudeRunning(paneID) {
			t.Error("expected IsClaudeRunning to return false for shell pane")
		}
	})

	t.Run("returns false for non-existent pane", func(t *testing.T) {
		if mgr.IsClaudeRunning("%99999") {
			t.Error("expected IsClaudeRunning to return false for non-existent pane")
		}
	})
}

func TestSessionOperations(t *testing.T) {
	if !tmuxAvailable() {
		t.Skip("tmux not available")
	}

	mgr, err := New()
	if err != nil {
		t.Fatalf("failed to create manager: %v", err)
	}

	sessionName := "test-session-ops-" + randomSuffix()

	t.Run("create and verify session", func(t *testing.T) {
		session, err := mgr.CreateSession(sessionName, "")
		if err != nil {
			t.Fatalf("CreateSession failed: %v", err)
		}
		defer mgr.KillSession(sessionName)

		if session.Name != sessionName {
			t.Errorf("expected session name %q, got %q", sessionName, session.Name)
		}

		exists, err := mgr.SessionExists(sessionName)
		if err != nil {
			t.Fatalf("SessionExists failed: %v", err)
		}
		if !exists {
			t.Error("SessionExists returned false for existing session")
		}
	})

	t.Run("get non-existent session", func(t *testing.T) {
		session, err := mgr.GetSession("nonexistent-" + randomSuffix())
		if err != nil {
			t.Fatalf("GetSession failed: %v", err)
		}
		if session != nil {
			t.Error("expected nil for non-existent session")
		}
	})
}

func TestPaneOperations(t *testing.T) {
	if !tmuxAvailable() {
		t.Skip("tmux not available")
	}

	mgr, err := New()
	if err != nil {
		t.Fatalf("failed to create manager: %v", err)
	}

	sessionName := "test-pane-ops-" + randomSuffix()
	session, err := mgr.CreateSession(sessionName, "")
	if err != nil {
		t.Fatalf("failed to create session: %v", err)
	}
	defer mgr.KillSession(sessionName)

	t.Run("list initial panes", func(t *testing.T) {
		panes, err := mgr.ListPanes(session)
		if err != nil {
			t.Fatalf("ListPanes failed: %v", err)
		}
		if len(panes) != 1 {
			t.Errorf("expected 1 initial pane, got %d", len(panes))
		}
	})

	t.Run("create and list new pane", func(t *testing.T) {
		pane, err := mgr.CreatePane(session, "test", "")
		if err != nil {
			t.Fatalf("CreatePane failed: %v", err)
		}
		if pane == nil {
			t.Fatal("CreatePane returned nil pane")
		}

		panes, err := mgr.ListPanes(session)
		if err != nil {
			t.Fatalf("ListPanes failed: %v", err)
		}
		if len(panes) != 2 {
			t.Errorf("expected 2 panes after split, got %d", len(panes))
		}
	})

	t.Run("get pane by ID", func(t *testing.T) {
		panes, _ := mgr.ListPanes(session)
		if len(panes) == 0 {
			t.Skip("no panes to test")
		}

		pane, err := mgr.GetPaneByID(session, panes[0].Id)
		if err != nil {
			t.Fatalf("GetPaneByID failed: %v", err)
		}
		if pane == nil {
			t.Error("GetPaneByID returned nil for existing pane")
		}
	})

	t.Run("get non-existent pane by ID", func(t *testing.T) {
		pane, err := mgr.GetPaneByID(session, "%99999")
		if err != nil {
			t.Fatalf("GetPaneByID failed: %v", err)
		}
		if pane != nil {
			t.Error("expected nil for non-existent pane")
		}
	})
}

func tmuxAvailable() bool {
	cmd := exec.Command("tmux", "-V")
	return cmd.Run() == nil
}

func randomSuffix() string {
	return strings.ReplaceAll(time.Now().Format("150405.000"), ".", "")
}
