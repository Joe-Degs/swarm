package cli

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/Joe-Degs/swarm/internal/types"
	"github.com/Joe-Degs/swarm/internal/worktree"
	"github.com/spf13/cobra"
)

var destroyCmd = &cobra.Command{
	Use:   "destroy [name]",
	Short: "Destroy a swarm session",
	Long: `Destroy a swarm session, killing the tmux session and
marking all agents as stopped. Use --force to skip confirmation.`,
	Args: cobra.ExactArgs(1),
	RunE: runDestroy,
}

var (
	destroyForce  bool
	destroyDelete bool
)

func init() {
	destroyCmd.Flags().BoolVarP(&destroyForce, "force", "f", false, "Skip confirmation")
	destroyCmd.Flags().BoolVar(&destroyDelete, "delete", false, "Delete session from database")
}

func runDestroy(cmd *cobra.Command, args []string) error {
	name := args[0]

	session, err := database.GetSessionByName(name)
	if err != nil {
		return fmt.Errorf("get session: %w", err)
	}
	if session == nil {
		return fmt.Errorf("session %q not found", name)
	}

	if !destroyForce {
		agentCount, _ := database.CountAgentsBySession(session.ID)
		fmt.Printf("This will destroy session %q with %d agents.\n", name, agentCount)
		fmt.Print("Continue? [y/N] ")

		reader := bufio.NewReader(os.Stdin)
		response, _ := reader.ReadString('\n')
		response = strings.TrimSpace(strings.ToLower(response))

		if response != "y" && response != "yes" {
			fmt.Println("Aborted.")
			return nil
		}
	}

	agents, err := database.ListAgentsBySession(session.ID)
	if err != nil {
		return fmt.Errorf("list agents: %w", err)
	}

	for _, a := range agents {
		if a.Branch != "" && a.WorkingDir != "" {
			if err := worktree.Remove(session.WorkingDir, a.WorkingDir); err != nil {
				fmt.Fprintf(os.Stderr, "warning: failed to remove worktree for %s: %v\n", a.Alias, err)
			}
		}
		if a.Status == types.AgentStatusRunning {
			if err := database.UpdateAgentStatus(a.ID, types.AgentStatusStopped); err != nil {
				fmt.Fprintf(os.Stderr, "warning: failed to update agent %s: %v\n", a.Alias, err)
			}
		}
	}

	if err := tmuxMgr.KillSession(session.TmuxSession); err != nil {
		fmt.Fprintf(os.Stderr, "warning: failed to kill tmux session: %v\n", err)
	}

	if destroyDelete {
		if err := database.DeleteSession(session.ID); err != nil {
			return fmt.Errorf("delete session: %w", err)
		}
		fmt.Printf("Session %q deleted.\n", name)
	} else {
		if err := database.UpdateSessionStatus(session.ID, types.SessionStatusDestroyed); err != nil {
			return fmt.Errorf("update session status: %w", err)
		}
		fmt.Printf("Session %q destroyed.\n", name)
	}

	return nil
}
