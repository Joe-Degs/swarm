package tmux

import (
	"fmt"
	"strings"

	"github.com/GianlucaP106/gotmux/gotmux"
)

type Manager struct {
	tmux *gotmux.Tmux
}

func New() (*Manager, error) {
	t, err := gotmux.DefaultTmux()
	if err != nil {
		return nil, fmt.Errorf("init tmux: %w", err)
	}
	return &Manager{tmux: t}, nil
}

func (m *Manager) CreateSession(name, workingDir string) (*gotmux.Session, error) {
	opts := &gotmux.SessionOptions{
		Name:           name,
		StartDirectory: workingDir,
	}
	session, err := m.tmux.NewSession(opts)
	if err != nil {
		return nil, fmt.Errorf("create session %q: %w", name, err)
	}
	return session, nil
}

func (m *Manager) GetSession(name string) (*gotmux.Session, error) {
	sessions, err := m.tmux.ListSessions()
	if err != nil {
		return nil, fmt.Errorf("list sessions: %w", err)
	}

	for _, s := range sessions {
		if s.Name == name {
			return s, nil
		}
	}
	return nil, nil
}

func (m *Manager) SessionExists(name string) (bool, error) {
	s, err := m.GetSession(name)
	if err != nil {
		return false, err
	}
	return s != nil, nil
}

func (m *Manager) KillSession(name string) error {
	session, err := m.GetSession(name)
	if err != nil {
		return err
	}
	if session == nil {
		return nil
	}
	return session.Kill()
}

func (m *Manager) CreatePane(session *gotmux.Session, name, workingDir string) (*gotmux.Pane, error) {
	windows, err := session.ListWindows()
	if err != nil {
		return nil, fmt.Errorf("list windows: %w", err)
	}

	if len(windows) == 0 {
		return nil, fmt.Errorf("session has no windows")
	}

	window := windows[0]
	panes, err := window.ListPanes()
	if err != nil {
		return nil, fmt.Errorf("list panes: %w", err)
	}

	if len(panes) == 0 {
		return nil, fmt.Errorf("window has no panes")
	}

	lastPane := panes[len(panes)-1]

	args := []string{"split-window", "-v", "-t", lastPane.Id}
	if workingDir != "" {
		args = append(args, "-c", workingDir)
	}

	_, err = m.tmux.Command(args...)
	if err != nil {
		return nil, fmt.Errorf("split pane: %w", err)
	}

	panes, err = window.ListPanes()
	if err != nil {
		return nil, fmt.Errorf("list panes after split: %w", err)
	}

	return panes[len(panes)-1], nil
}

func (m *Manager) SendToPane(pane *gotmux.Pane, text string) error {
	_, err := m.tmux.Command("send-keys", "-t", pane.Id, "-l", text)
	if err != nil {
		return fmt.Errorf("send text: %w", err)
	}
	_, err = m.tmux.Command("send-keys", "-t", pane.Id, "Enter")
	return err
}

func (m *Manager) GetPaneByID(session *gotmux.Session, paneID string) (*gotmux.Pane, error) {
	windows, err := session.ListWindows()
	if err != nil {
		return nil, fmt.Errorf("list windows: %w", err)
	}

	for _, w := range windows {
		panes, err := w.ListPanes()
		if err != nil {
			continue
		}
		for _, p := range panes {
			if p.Id == paneID {
				return p, nil
			}
		}
	}
	return nil, nil
}

func (m *Manager) ListPanes(session *gotmux.Session) ([]*gotmux.Pane, error) {
	windows, err := session.ListWindows()
	if err != nil {
		return nil, fmt.Errorf("list windows: %w", err)
	}

	var allPanes []*gotmux.Pane
	for _, w := range windows {
		panes, err := w.ListPanes()
		if err != nil {
			continue
		}
		allPanes = append(allPanes, panes...)
	}
	return allPanes, nil
}

func (m *Manager) StartClaudeInPane(pane *gotmux.Pane, task, model, systemPrompt string) error {
	cmd := "claude"
	if model != "" && model != "sonnet" {
		cmd += " --model " + shellEscape(model)
	}
	if systemPrompt != "" {
		cmd += " --append-system-prompt " + shellEscape(systemPrompt)
	}
	if task != "" {
		cmd += " " + shellEscape(task)
	}
	_, err := m.tmux.Command("send-keys", "-t", pane.Id, "-l", cmd)
	if err != nil {
		return fmt.Errorf("send command: %w", err)
	}
	_, err = m.tmux.Command("send-keys", "-t", pane.Id, "Enter")
	return err
}

func shellEscape(s string) string {
	if s == "" {
		return "''"
	}
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "'", "'\\''")
	return "'" + s + "'"
}

func (m *Manager) KillPane(pane *gotmux.Pane) error {
	return pane.Kill()
}

func (m *Manager) ApplyLayout(session *gotmux.Session) error {
	windows, err := session.ListWindows()
	if err != nil {
		return fmt.Errorf("list windows: %w", err)
	}

	if len(windows) > 0 {
		return windows[0].SelectLayout(gotmux.WindowLayoutTiled)
	}
	return nil
}

func (m *Manager) IsPaneAlive(paneID string) bool {
	output, err := m.tmux.Command("list-panes", "-a", "-F", "#{pane_id}")
	if err != nil {
		return false
	}
	for _, line := range strings.Split(output, "\n") {
		if strings.TrimSpace(line) == paneID {
			return true
		}
	}
	return false
}

func (m *Manager) GetPaneCommand(paneID string) (string, error) {
	output, err := m.tmux.Command("display-message", "-t", paneID, "-p", "#{pane_current_command}")
	if err != nil {
		return "", fmt.Errorf("get pane command: %w", err)
	}
	return strings.TrimSpace(output), nil
}

func (m *Manager) IsClaudeRunning(paneID string) bool {
	cmd, err := m.GetPaneCommand(paneID)
	if err != nil {
		return false
	}
	return cmd == "claude" || cmd == "node"
}

func (m *Manager) SetAgentEnv(pane *gotmux.Pane, agentID string) error {
	cmd := fmt.Sprintf("export SWARM_AGENT_ID=%s", agentID)
	_, err := m.tmux.Command("send-keys", "-t", pane.Id, "-l", cmd)
	if err != nil {
		return fmt.Errorf("send export: %w", err)
	}
	_, err = m.tmux.Command("send-keys", "-t", pane.Id, "Enter")
	return err
}

func (m *Manager) CapturePane(paneID string, lines int) (string, error) {
	args := []string{"capture-pane", "-p", "-t", paneID}
	if lines > 0 {
		args = append(args, "-S", fmt.Sprintf("-%d", lines))
	}
	output, err := m.tmux.Command(args...)
	if err != nil {
		return "", fmt.Errorf("capture pane: %w", err)
	}
	return output, nil
}
