package cli

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/spf13/cobra"
)

var agentsCmd = &cobra.Command{
	Use:   "agents",
	Short: "List agents in a session",
	Long:  `List all agents in the specified session with their status, model, and task.`,
	RunE:  runAgents,
}

var (
	agentsSession string
	agentsLive    bool
)

func init() {
	agentsCmd.Flags().StringVarP(&agentsSession, "session", "s", "", "Session name (required)")
	agentsCmd.Flags().BoolVarP(&agentsLive, "live", "l", false, "Show live pane/claude status")
	agentsCmd.MarkFlagRequired("session")
}

func runAgents(cmd *cobra.Command, args []string) error {
	session, err := database.GetSessionByName(agentsSession)
	if err != nil {
		return fmt.Errorf("get session: %w", err)
	}
	if session == nil {
		return fmt.Errorf("session %q not found", agentsSession)
	}

	agents, err := database.ListAgentsBySession(session.ID)
	if err != nil {
		return fmt.Errorf("list agents: %w", err)
	}

	if len(agents) == 0 {
		fmt.Println("No agents in session.")
		return nil
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	if agentsLive {
		fmt.Fprintln(w, "ID\tALIAS\tSTATUS\tLIVE\tMODEL\tBRANCH\tTASK")
	} else {
		fmt.Fprintln(w, "ID\tALIAS\tSTATUS\tMODEL\tBRANCH\tTASK")
	}

	for _, a := range agents {
		task := a.Task
		if len(task) > 40 {
			task = task[:37] + "..."
		}
		idDisplay := a.ID
		if len(idDisplay) > 8 {
			idDisplay = idDisplay[:8]
		}
		branch := a.Branch
		if branch == "" {
			branch = "-"
		}

		if agentsLive {
			live := getLiveStatus(a.PaneID)
			fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\t%s\n",
				idDisplay,
				a.Alias,
				a.Status,
				live,
				a.Model,
				branch,
				task,
			)
		} else {
			fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\n",
				idDisplay,
				a.Alias,
				a.Status,
				a.Model,
				branch,
				task,
			)
		}
	}

	w.Flush()
	return nil
}

func getLiveStatus(paneID string) string {
	if paneID == "" {
		return "?"
	}
	if !tmuxMgr.IsPaneAlive(paneID) {
		return "dead"
	}
	if tmuxMgr.IsClaudeRunning(paneID) {
		return "claude"
	}
	return "shell"
}
