package cli

import (
	"fmt"
	"os"
	"text/tabwriter"
	"time"

	"github.com/Joe-Degs/swarm/internal/types"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:     "list",
	Aliases: []string{"ls"},
	Short:   "List all swarm sessions",
	RunE:    runList,
}

var (
	listAll bool
)

func init() {
	listCmd.Flags().BoolVarP(&listAll, "all", "a", false, "Include stopped/destroyed sessions")
}

func runList(cmd *cobra.Command, args []string) error {
	sessions, err := database.ListSessions()
	if err != nil {
		return fmt.Errorf("list sessions: %w", err)
	}

	if len(sessions) == 0 {
		fmt.Println("No sessions found.")
		return nil
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "NAME\tSTATUS\tAGENTS\tCREATED\tDIRECTORY")

	for _, s := range sessions {
		if !listAll && s.Status != types.SessionStatusActive {
			continue
		}

		agentCount, _ := database.CountAgentsBySession(s.ID)
		age := formatAge(s.CreatedAt)

		fmt.Fprintf(w, "%s\t%s\t%d\t%s\t%s\n",
			s.Name,
			s.Status,
			agentCount,
			age,
			truncatePath(s.WorkingDir, 40),
		)
	}

	w.Flush()
	return nil
}

func formatAge(t time.Time) string {
	d := time.Since(t)

	if d < time.Minute {
		return fmt.Sprintf("%ds", int(d.Seconds()))
	}
	if d < time.Hour {
		return fmt.Sprintf("%dm", int(d.Minutes()))
	}
	if d < 24*time.Hour {
		return fmt.Sprintf("%dh", int(d.Hours()))
	}
	return fmt.Sprintf("%dd", int(d.Hours()/24))
}

func truncatePath(path string, maxLen int) string {
	if len(path) <= maxLen {
		return path
	}
	return "..." + path[len(path)-maxLen+3:]
}
