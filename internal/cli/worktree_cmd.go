package cli

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/Joe-Degs/swarm/internal/types"
	"github.com/Joe-Degs/swarm/internal/worktree"
	"github.com/spf13/cobra"
)

var worktreeCmd = &cobra.Command{
	Use:   "worktree",
	Short: "Manage git worktrees for agent isolation",
	Long:  `Commands for managing git worktrees used by agents for isolated development.`,
}

var worktreeListCmd = &cobra.Command{
	Use:   "list",
	Short: "List git worktrees in a session's working directory",
	RunE:  runWorktreeList,
}

var worktreePruneCmd = &cobra.Command{
	Use:   "prune",
	Short: "Clean up stale worktree references",
	RunE:  runWorktreePrune,
}

var worktreeMergeCmd = &cobra.Command{
	Use:   "merge <agent-alias>",
	Short: "Merge an agent's branch back to target and clean up",
	Long: `Merge an agent's worktree branch back to the target branch (default: main),
then remove the worktree, delete the branch, and prune stale references.
The agent must be stopped before merging.`,
	Args: cobra.ExactArgs(1),
	RunE: runWorktreeMerge,
}

var (
	worktreeSession      string
	worktreeMergeTarget  string
	worktreeMergeCleanup bool
)

func init() {
	worktreeCmd.AddCommand(worktreeListCmd)
	worktreeCmd.AddCommand(worktreePruneCmd)
	worktreeCmd.AddCommand(worktreeMergeCmd)

	worktreeListCmd.Flags().StringVarP(&worktreeSession, "session", "s", "", "Session name (required)")
	worktreeListCmd.MarkFlagRequired("session")

	worktreePruneCmd.Flags().StringVarP(&worktreeSession, "session", "s", "", "Session name (required)")
	worktreePruneCmd.MarkFlagRequired("session")

	worktreeMergeCmd.Flags().StringVarP(&worktreeSession, "session", "s", "", "Session name (required)")
	worktreeMergeCmd.Flags().StringVarP(&worktreeMergeTarget, "target", "t", "main", "Target branch to merge into")
	worktreeMergeCmd.Flags().BoolVar(&worktreeMergeCleanup, "cleanup", true, "Remove worktree and delete branch after merge")
	worktreeMergeCmd.MarkFlagRequired("session")
}

func runWorktreeList(cmd *cobra.Command, args []string) error {
	session, err := database.GetSessionByName(worktreeSession)
	if err != nil {
		return fmt.Errorf("get session: %w", err)
	}
	if session == nil {
		return fmt.Errorf("session %q not found", worktreeSession)
	}

	if !worktree.IsGitRepo(session.WorkingDir) {
		return fmt.Errorf("session working directory is not a git repository")
	}

	trees, err := worktree.List(session.WorkingDir)
	if err != nil {
		return fmt.Errorf("list worktrees: %w", err)
	}

	if len(trees) == 0 {
		fmt.Println("No worktrees found.")
		return nil
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "PATH\tBRANCH\tCOMMIT")

	for _, t := range trees {
		commit := t.Commit
		if len(commit) > 8 {
			commit = commit[:8]
		}
		branch := t.Branch
		if branch == "" {
			branch = "(detached)"
		}
		fmt.Fprintf(w, "%s\t%s\t%s\n", t.Path, branch, commit)
	}

	w.Flush()
	return nil
}

func runWorktreePrune(cmd *cobra.Command, args []string) error {
	session, err := database.GetSessionByName(worktreeSession)
	if err != nil {
		return fmt.Errorf("get session: %w", err)
	}
	if session == nil {
		return fmt.Errorf("session %q not found", worktreeSession)
	}

	if !worktree.IsGitRepo(session.WorkingDir) {
		return fmt.Errorf("session working directory is not a git repository")
	}

	if err := worktree.Prune(session.WorkingDir); err != nil {
		return fmt.Errorf("prune worktrees: %w", err)
	}

	fmt.Println("Worktrees pruned.")
	return nil
}

func runWorktreeMerge(cmd *cobra.Command, args []string) error {
	agentAlias := args[0]

	session, err := database.GetSessionByName(worktreeSession)
	if err != nil {
		return fmt.Errorf("get session: %w", err)
	}
	if session == nil {
		return fmt.Errorf("session %q not found", worktreeSession)
	}

	agent, err := database.GetAgentByAlias(session.ID, agentAlias)
	if err != nil {
		return fmt.Errorf("get agent: %w", err)
	}
	if agent == nil {
		return fmt.Errorf("agent %q not found in session %q", agentAlias, worktreeSession)
	}

	if agent.Branch == "" {
		return fmt.Errorf("agent %q is not on a worktree branch", agentAlias)
	}

	if agent.Status == types.AgentStatusRunning {
		return fmt.Errorf("agent %q is still running (stop it first)", agentAlias)
	}

	if !worktree.IsGitRepo(session.WorkingDir) {
		return fmt.Errorf("session working directory is not a git repository")
	}

	fmt.Printf("Merging branch %q into %q...\n", agent.Branch, worktreeMergeTarget)
	if err := worktree.MergeBranch(session.WorkingDir, agent.Branch, worktreeMergeTarget); err != nil {
		return fmt.Errorf("merge branch: %w", err)
	}
	fmt.Println("Merge successful.")

	if worktreeMergeCleanup {
		fmt.Printf("Removing worktree at %s...\n", agent.WorkingDir)
		if err := worktree.Remove(session.WorkingDir, agent.WorkingDir); err != nil {
			fmt.Fprintf(cmd.ErrOrStderr(), "warning: failed to remove worktree: %v\n", err)
		}

		fmt.Printf("Deleting branch %s...\n", agent.Branch)
		if err := worktree.DeleteBranch(session.WorkingDir, agent.Branch); err != nil {
			fmt.Fprintf(cmd.ErrOrStderr(), "warning: failed to delete branch: %v\n", err)
		}

		if err := worktree.Prune(session.WorkingDir); err != nil {
			fmt.Fprintf(cmd.ErrOrStderr(), "warning: failed to prune worktrees: %v\n", err)
		}

		fmt.Println("Cleanup complete.")
	}

	return nil
}
