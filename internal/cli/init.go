package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/Joe-Degs/swarm/internal/context"
	"github.com/Joe-Degs/swarm/internal/types"
	"github.com/oklog/ulid/v2"
	"github.com/spf13/cobra"
)

var initCmd = &cobra.Command{
	Use:   "init [name]",
	Short: "Initialize a new swarm session",
	Long: `Initialize a new swarm session with an optional name.
Creates a tmux session and registers it in the database.`,
	Args: cobra.MaximumNArgs(1),
	RunE: runInit,
}

var (
	initWorkDir string
	initModel   string
	initTask    string
)

func init() {
	initCmd.Flags().StringVarP(&initWorkDir, "dir", "d", "", "Working directory (defaults to current directory)")
	initCmd.Flags().StringVarP(&initModel, "model", "m", "", "Default model for agents (sonnet, opus, haiku)")
	initCmd.Flags().StringVarP(&initTask, "task", "t", "", "Initial task for the master agent")
}

func runInit(cmd *cobra.Command, args []string) error {
	name := ""
	if len(args) > 0 {
		name = args[0]
	}

	if name != "" {
		existing, err := database.GetSessionByName(name)
		if err != nil {
			return fmt.Errorf("check existing session: %w", err)
		}
		if existing != nil && existing.Status == types.SessionStatusActive {
			return fmt.Errorf("session %q already exists and is active", name)
		}
	}

	workDir := initWorkDir
	if workDir == "" {
		var err error
		workDir, err = os.Getwd()
		if err != nil {
			return fmt.Errorf("get working directory: %w", err)
		}
	}

	workDir, err := filepath.Abs(workDir)
	if err != nil {
		return fmt.Errorf("resolve working directory: %w", err)
	}

	sessionID := ulid.Make().String()
	if name == "" {
		name = fmt.Sprintf("swarm-%s", sessionID[:8])
	}

	tmuxName := fmt.Sprintf("swarm-%s", sessionID[:8])

	model := initModel
	if model == "" {
		model = cfg.DefaultModel
	}

	sessionConfig := &types.SessionConfig{
		DefaultModel: model,
		Autonomy:     cfg.Autonomy,
		UseWorktrees: cfg.UseWorktrees,
	}

	session := &types.Session{
		ID:          sessionID,
		Name:        name,
		TmuxSession: tmuxName,
		WorkingDir:  workDir,
		Status:      types.SessionStatusActive,
		CreatedAt:   time.Now().UTC(),
		Config:      sessionConfig,
	}

	if err := database.CreateSession(session); err != nil {
		return fmt.Errorf("create session record: %w", err)
	}

	tmuxSession, err := tmuxMgr.CreateSession(tmuxName, workDir)
	if err != nil {
		database.UpdateSessionStatus(sessionID, types.SessionStatusDestroyed)
		return fmt.Errorf("create tmux session: %w", err)
	}

	masterID := ulid.Make().String()
	masterAgent := &types.Agent{
		ID:         masterID,
		Alias:      "master",
		SessionID:  sessionID,
		PaneID:     "",
		Task:       initTask,
		WorkingDir: workDir,
		Model:      model,
		Status:     types.AgentStatusRunning,
		CreatedAt:  time.Now().UTC(),
	}

	panes, err := tmuxMgr.ListPanes(tmuxSession)
	if err == nil && len(panes) > 0 {
		masterAgent.PaneID = panes[0].Id
	}

	if err := database.CreateAgent(masterAgent); err != nil {
		tmuxMgr.KillSession(tmuxName)
		return fmt.Errorf("create master agent record: %w", err)
	}

	if err := context.GenerateMasterContext(cfg, session); err != nil {
		fmt.Fprintf(os.Stderr, "warning: failed to generate master context: %v\n", err)
	}

	if err := createClaudeSettings(workDir); err != nil {
		fmt.Fprintf(os.Stderr, "warning: failed to create claude settings: %v\n", err)
	}

	if len(panes) > 0 {
		if err := tmuxMgr.SetAgentEnv(panes[0], masterID); err != nil {
			fmt.Fprintf(os.Stderr, "warning: failed to set agent env: %v\n", err)
		}
	}

	fmt.Printf("Session created: %s\n", name)
	fmt.Printf("  ID: %s\n", sessionID)
	fmt.Printf("  tmux: %s\n", tmuxName)
	fmt.Printf("  dir: %s\n", workDir)
	fmt.Printf("\nAttach with: tmux attach -t %s\n", tmuxName)

	return nil
}

func createClaudeSettings(workDir string) error {
	claudeDir := filepath.Join(workDir, ".claude")
	if err := os.MkdirAll(claudeDir, 0755); err != nil {
		return fmt.Errorf("create .claude dir: %w", err)
	}

	settingsPath := filepath.Join(claudeDir, "settings.json")

	if _, err := os.Stat(settingsPath); err == nil {
		return nil
	}

	swarmBin, err := os.Executable()
	if err != nil {
		swarmBin = "swarm"
	}

	settings := map[string]interface{}{
		"permissions": map[string]interface{}{
			"allow": []string{
				fmt.Sprintf("Bash(%s *)", swarmBin),
				"Bash(swarm *)",
			},
		},
	}

	data, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal settings: %w", err)
	}

	if err := os.WriteFile(settingsPath, data, 0644); err != nil {
		return fmt.Errorf("write settings: %w", err)
	}

	return nil
}
