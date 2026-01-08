package cli

import (
	"fmt"

	"github.com/Joe-Degs/swarm/internal/types"
	"github.com/spf13/cobra"
)

var checkCmd = &cobra.Command{
	Use:   "check [session]",
	Short: "Check and update agent health status",
	Long: `Check the health of all agents in a session and update their status.

Detects agents whose tmux panes have died or whose Claude processes have exited.
Updates agent status to 'failed' if the pane is gone, or 'idle' if Claude exited.`,
	Args: cobra.MaximumNArgs(1),
	RunE: runCheck,
}

var (
	checkAll bool
)

func init() {
	checkCmd.Flags().BoolVarP(&checkAll, "all", "a", false, "Check all active sessions")
}

func runCheck(cmd *cobra.Command, args []string) error {
	var sessions []*types.Session

	if checkAll {
		allSessions, err := database.ListSessions()
		if err != nil {
			return fmt.Errorf("list sessions: %w", err)
		}
		for _, s := range allSessions {
			if s.Status == types.SessionStatusActive {
				sessions = append(sessions, s)
			}
		}
	} else if len(args) > 0 {
		session, err := database.GetSessionByName(args[0])
		if err != nil {
			return fmt.Errorf("get session: %w", err)
		}
		if session == nil {
			return fmt.Errorf("session %q not found", args[0])
		}
		sessions = []*types.Session{session}
	} else {
		allSessions, err := database.ListSessions()
		if err != nil {
			return fmt.Errorf("list sessions: %w", err)
		}
		for _, s := range allSessions {
			if s.Status == types.SessionStatusActive {
				sessions = append(sessions, s)
			}
		}
	}

	if len(sessions) == 0 {
		fmt.Println("No active sessions to check.")
		return nil
	}

	totalChecked := 0
	totalUpdated := 0

	for _, session := range sessions {
		checked, updated, err := checkSessionAgents(session)
		if err != nil {
			fmt.Fprintf(cmd.ErrOrStderr(), "warning: failed to check session %s: %v\n", session.Name, err)
			continue
		}
		totalChecked += checked
		totalUpdated += updated
	}

	fmt.Printf("Checked %d agents across %d sessions. Updated %d status(es).\n",
		totalChecked, len(sessions), totalUpdated)

	return nil
}

func checkSessionAgents(session *types.Session) (checked, updated int, err error) {
	agents, err := database.ListAgentsBySession(session.ID)
	if err != nil {
		return 0, 0, fmt.Errorf("list agents: %w", err)
	}

	for _, agent := range agents {
		if agent.Status != types.AgentStatusRunning {
			continue
		}
		checked++

		if agent.PaneID == "" {
			continue
		}

		paneAlive := tmuxMgr.IsPaneAlive(agent.PaneID)
		if !paneAlive {
			if err := database.UpdateAgentStatus(agent.ID, types.AgentStatusFailed); err != nil {
				fmt.Printf("  warning: failed to update %s status: %v\n", agent.Alias, err)
				continue
			}
			fmt.Printf("  %s: pane died -> failed\n", agent.Alias)
			updated++
			continue
		}

		claudeRunning := tmuxMgr.IsClaudeRunning(agent.PaneID)
		if !claudeRunning {
			if err := database.UpdateAgentStatus(agent.ID, types.AgentStatusIdle); err != nil {
				fmt.Printf("  warning: failed to update %s status: %v\n", agent.Alias, err)
				continue
			}
			fmt.Printf("  %s: claude exited -> idle\n", agent.Alias)
			updated++
		}
	}

	return checked, updated, nil
}
