package cli

import (
	"fmt"
	"time"

	"github.com/Joe-Degs/swarm/internal/context"
	"github.com/Joe-Degs/swarm/internal/types"
	"github.com/Joe-Degs/swarm/internal/worktree"
	"github.com/oklog/ulid/v2"
	"github.com/spf13/cobra"
)

var spawnCmd = &cobra.Command{
	Use:   "spawn <task>",
	Short: "Spawn a new agent in a session",
	Long: `Spawn a new worker agent in the specified session.
Creates a new tmux pane and registers the agent in the database.
Does not start Claude automatically - the pane is left empty for manual or later startup.`,
	Args: cobra.ExactArgs(1),
	RunE: runSpawn,
}

var (
	spawnSession string
	spawnAlias   string
	spawnModel   string
	spawnBranch  string
	spawnStart   bool
)

func init() {
	spawnCmd.Flags().StringVarP(&spawnSession, "session", "s", "", "Session name (required)")
	spawnCmd.Flags().StringVarP(&spawnAlias, "alias", "a", "", "Agent alias (auto-generated if not provided)")
	spawnCmd.Flags().StringVarP(&spawnModel, "model", "m", "", "Model for the agent (defaults to session default)")
	spawnCmd.Flags().StringVarP(&spawnBranch, "branch", "b", "", "Create git worktree on this branch for isolated development")
	spawnCmd.Flags().BoolVar(&spawnStart, "start", false, "Start Claude automatically with the task")
	spawnCmd.MarkFlagRequired("session")
}

func runSpawn(cmd *cobra.Command, args []string) error {
	task := args[0]

	session, err := database.GetSessionByName(spawnSession)
	if err != nil {
		return fmt.Errorf("get session: %w", err)
	}
	if session == nil {
		return fmt.Errorf("session %q not found", spawnSession)
	}
	if session.Status != types.SessionStatusActive {
		return fmt.Errorf("session %q is not active (status: %s)", spawnSession, session.Status)
	}

	alias := spawnAlias
	if alias == "" {
		alias, err = generateWorkerAlias(session.ID)
		if err != nil {
			return fmt.Errorf("generate alias: %w", err)
		}
	} else {
		existing, err := database.GetAgentByAlias(session.ID, alias)
		if err != nil {
			return fmt.Errorf("check alias: %w", err)
		}
		if existing != nil {
			return fmt.Errorf("alias %q already exists in session", alias)
		}
	}

	model := spawnModel
	if model == "" {
		if session.Config != nil && session.Config.DefaultModel != "" {
			model = session.Config.DefaultModel
		} else {
			model = "sonnet"
		}
	}

	tmuxSession, err := tmuxMgr.GetSession(session.TmuxSession)
	if err != nil {
		return fmt.Errorf("get tmux session: %w", err)
	}
	if tmuxSession == nil {
		return fmt.Errorf("tmux session %q not found (try: swarm resume %s)", session.TmuxSession, session.Name)
	}

	workingDir := session.WorkingDir
	branch := spawnBranch

	if branch != "" {
		if !worktree.IsGitRepo(session.WorkingDir) {
			return fmt.Errorf("session working directory is not a git repository (required for --branch)")
		}
		worktreePath, err := worktree.Add(session.WorkingDir, alias, branch)
		if err != nil {
			return fmt.Errorf("create worktree: %w", err)
		}
		workingDir = worktreePath
		fmt.Printf("Created worktree at %s on branch %s\n", worktreePath, branch)
	}

	pane, err := tmuxMgr.CreatePane(tmuxSession, alias, workingDir)
	if err != nil {
		if branch != "" {
			if rmErr := worktree.Remove(session.WorkingDir, workingDir); rmErr != nil {
				fmt.Fprintf(cmd.ErrOrStderr(), "warning: failed to clean up worktree: %v\n", rmErr)
			}
		}
		return fmt.Errorf("create pane: %w", err)
	}

	if err := tmuxMgr.ApplyLayout(tmuxSession); err != nil {
		fmt.Fprintf(cmd.ErrOrStderr(), "warning: failed to apply layout: %v\n", err)
	}

	agentID := ulid.Make().String()
	agent := &types.Agent{
		ID:         agentID,
		Alias:      alias,
		SessionID:  session.ID,
		PaneID:     pane.Id,
		Task:       task,
		WorkingDir: workingDir,
		Branch:     branch,
		Model:      model,
		Status:     types.AgentStatusRunning,
		CreatedAt:  time.Now().UTC(),
	}

	if err := database.CreateAgent(agent); err != nil {
		if killErr := tmuxMgr.KillPane(pane); killErr != nil {
			fmt.Fprintf(cmd.ErrOrStderr(), "warning: failed to clean up pane %s: %v\n", pane.Id, killErr)
		}
		if branch != "" {
			if rmErr := worktree.Remove(session.WorkingDir, workingDir); rmErr != nil {
				fmt.Fprintf(cmd.ErrOrStderr(), "warning: failed to clean up worktree: %v\n", rmErr)
			}
		}
		return fmt.Errorf("create agent record: %w", err)
	}

	if err := context.GenerateWorkerContext(cfg, session, agent); err != nil {
		fmt.Fprintf(cmd.ErrOrStderr(), "warning: failed to generate worker context: %v\n", err)
	}

	if err := tmuxMgr.SetAgentEnv(pane, agentID); err != nil {
		fmt.Fprintf(cmd.ErrOrStderr(), "warning: failed to set agent env: %v\n", err)
	}

	if spawnStart {
		workerCtx := generateAgentContext(alias, branch)
		if err := tmuxMgr.StartClaudeInPane(pane, task, model, workerCtx); err != nil {
			fmt.Fprintf(cmd.ErrOrStderr(), "warning: failed to start claude: %v\n", err)
		}
	}

	fmt.Printf("Agent spawned: %s\n", alias)
	fmt.Printf("  ID: %s\n", agentID)
	fmt.Printf("  Task: %s\n", task)
	fmt.Printf("  Model: %s\n", model)
	if branch != "" {
		fmt.Printf("  Branch: %s\n", branch)
		fmt.Printf("  Worktree: %s\n", workingDir)
	}
	fmt.Printf("  Pane: %s\n", pane.Id)
	if spawnStart {
		fmt.Printf("  Claude: started\n")
	}

	return nil
}

func generateAgentContext(alias, branch string) string {
	context := fmt.Sprintf("You are agent '%s' in a swarm session with multiple agents working in parallel.", alias)
	if branch != "" {
		context += fmt.Sprintf(" You are working on branch '%s' in an isolated worktree.", branch)
	}
	context += " Focus on your assigned task. Commit your work frequently. Do not modify files outside your task scope."
	return context
}

func generateWorkerAlias(sessionID string) (string, error) {
	for i := 1; ; i++ {
		candidate := fmt.Sprintf("worker-%d", i)
		existing, err := database.GetAgentByAlias(sessionID, candidate)
		if err != nil {
			return "", fmt.Errorf("check alias %q: %w", candidate, err)
		}
		if existing == nil {
			return candidate, nil
		}
		if i > 1000 {
			return "", fmt.Errorf("too many workers (>1000)")
		}
	}
}
