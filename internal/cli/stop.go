package cli

import (
	"fmt"

	"github.com/Joe-Degs/swarm/internal/types"
	"github.com/Joe-Degs/swarm/internal/worktree"
	"github.com/spf13/cobra"
)

var stopCmd = &cobra.Command{
	Use:   "stop <agent>",
	Short: "Stop an agent",
	Long: `Stop an agent by its ULID or alias.
Kills the agent's tmux pane and marks it as stopped in the database.`,
	Args: cobra.ExactArgs(1),
	RunE: runStop,
}

var stopSession string

func init() {
	stopCmd.Flags().StringVarP(&stopSession, "session", "s", "", "Session name (required)")
	stopCmd.MarkFlagRequired("session")
}

func runStop(cmd *cobra.Command, args []string) error {
	identifier := args[0]

	session, err := database.GetSessionByName(stopSession)
	if err != nil {
		return fmt.Errorf("get session: %w", err)
	}
	if session == nil {
		return fmt.Errorf("session %q not found", stopSession)
	}

	agent, err := resolveAgent(identifier, session.ID)
	if err != nil {
		return err
	}

	if agent.Status == types.AgentStatusStopped {
		fmt.Printf("Agent %q is already stopped.\n", agent.Alias)
		return nil
	}

	tmuxSession, err := tmuxMgr.GetSession(session.TmuxSession)
	if err != nil {
		fmt.Fprintf(cmd.ErrOrStderr(), "warning: failed to get tmux session: %v\n", err)
	}

	if tmuxSession != nil && agent.PaneID != "" {
		pane, err := tmuxMgr.GetPaneByID(tmuxSession, agent.PaneID)
		if err != nil {
			fmt.Fprintf(cmd.ErrOrStderr(), "warning: failed to get pane: %v\n", err)
		}
		if pane != nil {
			if err := tmuxMgr.KillPane(pane); err != nil {
				fmt.Fprintf(cmd.ErrOrStderr(), "warning: failed to kill pane: %v\n", err)
			}
		}
	}

	if err := database.UpdateAgentStatus(agent.ID, types.AgentStatusStopped); err != nil {
		return fmt.Errorf("update agent status: %w", err)
	}

	if agent.Branch != "" && agent.WorkingDir != "" {
		if err := worktree.Remove(session.WorkingDir, agent.WorkingDir); err != nil {
			fmt.Fprintf(cmd.ErrOrStderr(), "warning: failed to remove worktree: %v\n", err)
		}
	}

	fmt.Printf("Agent stopped: %s\n", agent.Alias)
	return nil
}

func resolveAgent(identifier, sessionID string) (*types.Agent, error) {
	agent, err := database.GetAgent(identifier)
	if err != nil {
		return nil, fmt.Errorf("query agent: %w", err)
	}
	if agent != nil {
		if agent.SessionID != sessionID {
			return nil, fmt.Errorf("agent %q belongs to a different session", identifier)
		}
		return agent, nil
	}

	agent, err = database.GetAgentByAlias(sessionID, identifier)
	if err != nil {
		return nil, fmt.Errorf("query agent by alias: %w", err)
	}
	if agent == nil {
		return nil, fmt.Errorf("agent %q not found in session", identifier)
	}
	return agent, nil
}
