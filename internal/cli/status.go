package cli

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/Joe-Degs/swarm/internal/types"
	"github.com/spf13/cobra"
)

var statusCmd = &cobra.Command{
	Use:   "status [name]",
	Short: "Show status of a swarm session",
	Long: `Show detailed status of a swarm session including agents,
messages, and current plan information.`,
	Args: cobra.ExactArgs(1),
	RunE: runStatus,
}

func runStatus(cmd *cobra.Command, args []string) error {
	name := args[0]

	session, err := database.GetSessionByName(name)
	if err != nil {
		return fmt.Errorf("get session: %w", err)
	}
	if session == nil {
		return fmt.Errorf("session %q not found", name)
	}

	tmuxExists, _ := tmuxMgr.SessionExists(session.TmuxSession)

	fmt.Printf("Session: %s\n", session.Name)
	fmt.Printf("  ID: %s\n", session.ID)
	fmt.Printf("  Status: %s\n", session.Status)
	fmt.Printf("  tmux: %s", session.TmuxSession)
	if tmuxExists {
		fmt.Printf(" (running)")
	} else {
		fmt.Printf(" (not found)")
	}
	fmt.Println()
	fmt.Printf("  Directory: %s\n", session.WorkingDir)
	fmt.Printf("  Created: %s\n", session.CreatedAt.Format("2006-01-02 15:04:05"))

	if session.Config != nil {
		fmt.Printf("  Model: %s\n", session.Config.DefaultModel)
		fmt.Printf("  Autonomy: %s\n", session.Config.Autonomy)
	}

	agents, err := database.ListAgentsBySession(session.ID)
	if err != nil {
		return fmt.Errorf("list agents: %w", err)
	}

	fmt.Printf("\nAgents (%d):\n", len(agents))
	if len(agents) > 0 {
		w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		fmt.Fprintln(w, "  ALIAS\tSTATUS\tMODEL\tTASK")
		for _, a := range agents {
			task := a.Task
			if len(task) > 40 {
				task = task[:37] + "..."
			}
			fmt.Fprintf(w, "  %s\t%s\t%s\t%s\n",
				a.Alias,
				a.Status,
				a.Model,
				task,
			)
		}
		w.Flush()
	}

	plan, err := database.GetLatestPlan(session.ID)
	if err != nil {
		return fmt.Errorf("get plan: %w", err)
	}

	if plan != nil {
		fmt.Printf("\nCurrent Plan (v%d):\n", plan.Version)
		fmt.Printf("  Title: %s\n", plan.Title)
		fmt.Printf("  Author: %s\n", plan.Author)

		var pending, inProgress, done int
		for _, t := range plan.Tasks {
			switch t.Status {
			case types.TaskStatusPending:
				pending++
			case types.TaskStatusInProgress:
				inProgress++
			case types.TaskStatusDone:
				done++
			}
		}
		total := len(plan.Tasks)
		fmt.Printf("  Tasks: %d/%d done", done, total)
		if inProgress > 0 {
			fmt.Printf(", %d in progress", inProgress)
		}
		fmt.Println()
	}

	msgCount, _ := database.CountMessagesBySession(session.ID)
	fmt.Printf("\nMessages: %d\n", msgCount)

	return nil
}
