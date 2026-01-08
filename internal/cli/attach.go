package cli

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/Joe-Degs/swarm/internal/types"
	"github.com/spf13/cobra"
)

var attachCmd = &cobra.Command{
	Use:   "attach <agent>",
	Short: "Attach to an agent's pane",
	Long: `Attach to an agent's tmux pane by its ULID or alias.
This will switch your terminal to the agent's pane within the tmux session.`,
	Args: cobra.ExactArgs(1),
	RunE: runAttach,
}

var attachSession string

func init() {
	attachCmd.Flags().StringVarP(&attachSession, "session", "s", "", "Session name (required)")
	attachCmd.MarkFlagRequired("session")
}

func runAttach(cmd *cobra.Command, args []string) error {
	identifier := args[0]

	session, err := database.GetSessionByName(attachSession)
	if err != nil {
		return fmt.Errorf("get session: %w", err)
	}
	if session == nil {
		return fmt.Errorf("session %q not found", attachSession)
	}

	agent, err := resolveAgent(identifier, session.ID)
	if err != nil {
		return err
	}

	if agent.Status == types.AgentStatusStopped {
		fmt.Fprintf(cmd.ErrOrStderr(), "warning: agent %q is stopped, pane may not exist\n", agent.Alias)
	}

	if agent.PaneID == "" {
		return fmt.Errorf("agent %q has no associated pane", agent.Alias)
	}

	tmuxCmd := exec.Command("tmux", "select-pane", "-t", agent.PaneID)
	tmuxCmd.Stdin = os.Stdin
	tmuxCmd.Stdout = os.Stdout
	tmuxCmd.Stderr = os.Stderr

	if err := tmuxCmd.Run(); err != nil {
		return fmt.Errorf("select pane: %w", err)
	}

	return nil
}
