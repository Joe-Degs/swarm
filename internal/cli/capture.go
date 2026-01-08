package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

var captureCmd = &cobra.Command{
	Use:   "capture <agent>",
	Short: "Capture an agent's pane output",
	Long: `Capture the current contents of an agent's tmux pane.

Use this to see what an agent is currently displaying, useful for
monitoring progress or debugging issues.`,
	Args: cobra.ExactArgs(1),
	RunE: runCapture,
}

var (
	captureSession string
	captureLines   int
)

func init() {
	captureCmd.Flags().StringVarP(&captureSession, "session", "s", "", "Session name")
	captureCmd.Flags().IntVarP(&captureLines, "lines", "n", 50, "Number of lines to capture")
}

func runCapture(cmd *cobra.Command, args []string) error {
	agentAlias := args[0]

	session, _, err := resolveSessionContext(captureSession)
	if err != nil {
		return err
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

	output, err := tmuxMgr.CapturePane(agent.PaneID, captureLines)
	if err != nil {
		return fmt.Errorf("capture pane: %w", err)
	}

	fmt.Print(output)
	return nil
}
