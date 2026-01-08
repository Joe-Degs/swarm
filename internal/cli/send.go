package cli

import (
	"fmt"
	"os"

	"github.com/GianlucaP106/gotmux/gotmux"
	"github.com/Joe-Degs/swarm/internal/types"
	"github.com/spf13/cobra"
)

var sendCmd = &cobra.Command{
	Use:   "send <agent> <message>",
	Short: "Send a message to an agent's tmux pane",
	Long: `Send a message directly to an agent's tmux pane.

The message appears as input in the agent's Claude session.
Use this for master-to-worker directives or human intervention.`,
	Args: cobra.ExactArgs(2),
	RunE: runSend,
}

var (
	sendSession string
	sendAll     bool
)

func init() {
	sendCmd.Flags().StringVarP(&sendSession, "session", "s", "", "Session name")
	sendCmd.Flags().BoolVar(&sendAll, "all", false, "Send to all workers (excluding master)")
}

func runSend(cmd *cobra.Command, args []string) error {
	agentAlias := args[0]
	message := args[1]

	session, _, err := resolveSessionContext(sendSession)
	if err != nil {
		return err
	}

	if session.Status != types.SessionStatusActive {
		return fmt.Errorf("session %q is not active (status: %s)", session.Name, session.Status)
	}

	tmuxSession, err := tmuxMgr.GetSession(session.TmuxSession)
	if err != nil {
		return fmt.Errorf("get tmux session: %w", err)
	}
	if tmuxSession == nil {
		return fmt.Errorf("tmux session %q not found", session.TmuxSession)
	}

	if sendAll {
		return sendToAllWorkers(session, tmuxSession, message)
	}

	agent, err := resolveAgent(agentAlias, session.ID)
	if err != nil {
		return err
	}

	if agent.PaneID == "" {
		return fmt.Errorf("agent %q has no pane ID", agent.Alias)
	}

	if !tmuxMgr.IsPaneAlive(agent.PaneID) {
		return fmt.Errorf("agent %q pane is not alive", agent.Alias)
	}

	pane, err := tmuxMgr.GetPaneByID(tmuxSession, agent.PaneID)
	if err != nil {
		return fmt.Errorf("get pane: %w", err)
	}
	if pane == nil {
		return fmt.Errorf("pane %s not found", agent.PaneID)
	}

	if err := tmuxMgr.SendToPane(pane, message); err != nil {
		return fmt.Errorf("send to pane: %w", err)
	}

	fmt.Printf("Sent to %s: %s\n", agent.Alias, truncate(message, 60))
	return nil
}

func sendToAllWorkers(session *types.Session, tmuxSess *gotmux.Session, message string) error {
	agents, err := database.ListAgentsBySession(session.ID)
	if err != nil {
		return fmt.Errorf("list agents: %w", err)
	}

	sentCount := 0
	for _, agent := range agents {
		if agent.Alias == "master" {
			continue
		}
		if agent.Status != types.AgentStatusRunning {
			continue
		}
		if agent.PaneID == "" || !tmuxMgr.IsPaneAlive(agent.PaneID) {
			fmt.Fprintf(os.Stderr, "warning: skipping %s (pane not alive)\n", agent.Alias)
			continue
		}

		pane, err := tmuxMgr.GetPaneByID(tmuxSess, agent.PaneID)
		if err != nil || pane == nil {
			fmt.Fprintf(os.Stderr, "warning: skipping %s (pane not found)\n", agent.Alias)
			continue
		}

		if err := tmuxMgr.SendToPane(pane, message); err != nil {
			fmt.Fprintf(os.Stderr, "warning: failed to send to %s: %v\n", agent.Alias, err)
			continue
		}
		sentCount++
	}

	fmt.Printf("Sent to %d workers: %s\n", sentCount, truncate(message, 60))
	return nil
}
