package cli

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/Joe-Degs/swarm/internal/types"
	"github.com/spf13/cobra"
)

var resumeCmd = &cobra.Command{
	Use:   "resume [name]",
	Short: "Resume a stopped swarm session",
	Long: `Resume a stopped swarm session. This recreates the tmux session
and restarts agents that were running when the session was stopped.`,
	Args: cobra.ExactArgs(1),
	RunE: runResume,
}

var (
	resumeAttach bool
)

func init() {
	resumeCmd.Flags().BoolVarP(&resumeAttach, "attach", "a", false, "Attach to tmux session after resume")
}

func runResume(cmd *cobra.Command, args []string) error {
	name := args[0]

	session, err := database.GetSessionByName(name)
	if err != nil {
		return fmt.Errorf("get session: %w", err)
	}
	if session == nil {
		return fmt.Errorf("session %q not found", name)
	}

	if session.Status == types.SessionStatusActive {
		exists, _ := tmuxMgr.SessionExists(session.TmuxSession)
		if exists {
			fmt.Printf("Session %q is already active.\n", name)
			if resumeAttach {
				return attachToTmux(session.TmuxSession)
			}
			fmt.Printf("Attach with: tmux attach -t %s\n", session.TmuxSession)
			return nil
		}
	}

	if session.Status == types.SessionStatusDestroyed {
		return fmt.Errorf("session %q has been destroyed and cannot be resumed", name)
	}

	tmuxSession, err := tmuxMgr.CreateSession(session.TmuxSession, session.WorkingDir)
	if err != nil {
		return fmt.Errorf("create tmux session: %w", err)
	}

	if err := database.UpdateSessionStatus(session.ID, types.SessionStatusActive); err != nil {
		return fmt.Errorf("update session status: %w", err)
	}

	agents, err := database.ListAgentsBySession(session.ID)
	if err != nil {
		return fmt.Errorf("list agents: %w", err)
	}

	panes, _ := tmuxMgr.ListPanes(tmuxSession)
	masterPane := panes[0]

	for _, a := range agents {
		if a.Alias == "master" {
			if err := database.UpdateAgentPaneID(a.ID, masterPane.Id); err != nil {
				fmt.Fprintf(os.Stderr, "warning: failed to update master pane ID: %v\n", err)
			}
			if a.Task != "" {
				if err := tmuxMgr.StartClaudeInPane(masterPane, a.Task, a.Model, ""); err != nil {
					fmt.Fprintf(os.Stderr, "warning: failed to restart master agent: %v\n", err)
				}
			}
			if err := database.UpdateAgentStatus(a.ID, types.AgentStatusRunning); err != nil {
				fmt.Fprintf(os.Stderr, "warning: failed to update agent status: %v\n", err)
			}
			continue
		}

		if a.Status == types.AgentStatusStopped {
			pane, err := tmuxMgr.CreatePane(tmuxSession, a.Alias, a.WorkingDir)
			if err != nil {
				fmt.Fprintf(os.Stderr, "warning: failed to create pane for %s: %v\n", a.Alias, err)
				continue
			}

			if err := database.UpdateAgentPaneID(a.ID, pane.Id); err != nil {
				fmt.Fprintf(os.Stderr, "warning: failed to update pane ID for %s: %v\n", a.Alias, err)
			}

			if a.Task != "" {
				if err := tmuxMgr.StartClaudeInPane(pane, a.Task, a.Model, ""); err != nil {
					fmt.Fprintf(os.Stderr, "warning: failed to restart %s: %v\n", a.Alias, err)
				}
			}

			if err := database.UpdateAgentStatus(a.ID, types.AgentStatusRunning); err != nil {
				fmt.Fprintf(os.Stderr, "warning: failed to update agent status: %v\n", err)
			}
		}
	}

	if err := tmuxMgr.ApplyLayout(tmuxSession); err != nil {
		fmt.Fprintf(os.Stderr, "warning: failed to apply layout: %v\n", err)
	}

	fmt.Printf("Session %q resumed.\n", name)

	if resumeAttach {
		return attachToTmux(session.TmuxSession)
	}

	fmt.Printf("Attach with: tmux attach -t %s\n", session.TmuxSession)
	return nil
}

func attachToTmux(sessionName string) error {
	cmd := exec.Command("tmux", "attach", "-t", sessionName)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
