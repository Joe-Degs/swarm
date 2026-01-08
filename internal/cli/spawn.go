package cli

import (
	"fmt"
	"time"

	"github.com/Joe-Degs/swarm/internal/types"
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
)

func init() {
	spawnCmd.Flags().StringVarP(&spawnSession, "session", "s", "", "Session name (required)")
	spawnCmd.Flags().StringVarP(&spawnAlias, "alias", "a", "", "Agent alias (auto-generated if not provided)")
	spawnCmd.Flags().StringVarP(&spawnModel, "model", "m", "", "Model for the agent (defaults to session default)")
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

	pane, err := tmuxMgr.CreatePane(tmuxSession, alias, session.WorkingDir)
	if err != nil {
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
		WorkingDir: session.WorkingDir,
		Model:      model,
		Status:     types.AgentStatusRunning,
		CreatedAt:  time.Now().UTC(),
	}

	if err := database.CreateAgent(agent); err != nil {
		if killErr := tmuxMgr.KillPane(pane); killErr != nil {
			fmt.Fprintf(cmd.ErrOrStderr(), "warning: failed to clean up pane %s: %v\n", pane.Id, killErr)
		}
		return fmt.Errorf("create agent record: %w", err)
	}

	fmt.Printf("Agent spawned: %s\n", alias)
	fmt.Printf("  ID: %s\n", agentID)
	fmt.Printf("  Task: %s\n", task)
	fmt.Printf("  Model: %s\n", model)
	fmt.Printf("  Pane: %s\n", pane.Id)

	return nil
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
