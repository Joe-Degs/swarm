package cli

import (
	"fmt"
	"os"

	"github.com/Joe-Degs/swarm/internal/context"
	"github.com/Joe-Degs/swarm/internal/types"
	"github.com/spf13/cobra"
)

var startCmd = &cobra.Command{
	Use:   "start <agent>",
	Short: "Start Claude in an agent's pane",
	Long: `Start Claude in an existing agent's pane with the agent's context.

The agent must already be spawned. This command reads the agent's context file
and starts Claude with the appropriate system prompt and task.`,
	Args: cobra.ExactArgs(1),
	RunE: runStart,
}

var startSession string

func init() {
	startCmd.Flags().StringVarP(&startSession, "session", "s", "", "Session name (required)")
	startCmd.MarkFlagRequired("session")
}

func runStart(cmd *cobra.Command, args []string) error {
	alias := args[0]

	session, err := database.GetSessionByName(startSession)
	if err != nil {
		return fmt.Errorf("get session: %w", err)
	}
	if session == nil {
		return fmt.Errorf("session %q not found", startSession)
	}
	if session.Status != types.SessionStatusActive {
		return fmt.Errorf("session %q is not active (status: %s)", startSession, session.Status)
	}

	agent, err := database.GetAgentByAlias(session.ID, alias)
	if err != nil {
		return fmt.Errorf("get agent: %w", err)
	}
	if agent == nil {
		return fmt.Errorf("agent %q not found in session %q", alias, startSession)
	}

	if agent.PaneID == "" {
		return fmt.Errorf("agent %q has no pane ID", alias)
	}

	if !tmuxMgr.IsPaneAlive(agent.PaneID) {
		return fmt.Errorf("agent %q pane is not alive (try: swarm check %s)", alias, startSession)
	}

	if tmuxMgr.IsClaudeRunning(agent.PaneID) {
		fmt.Printf("Claude is already running in %s's pane.\n", alias)
		return nil
	}

	tmuxSession, err := tmuxMgr.GetSession(session.TmuxSession)
	if err != nil {
		return fmt.Errorf("get tmux session: %w", err)
	}
	if tmuxSession == nil {
		return fmt.Errorf("tmux session not found")
	}

	pane, err := tmuxMgr.GetPaneByID(tmuxSession, agent.PaneID)
	if err != nil {
		return fmt.Errorf("get pane: %w", err)
	}
	if pane == nil {
		return fmt.Errorf("pane %s not found", agent.PaneID)
	}

	var systemPrompt string
	if alias == "master" {
		contextPath := context.GetMasterContextPath(cfg, session.ID)
		content, err := os.ReadFile(contextPath)
		if err != nil {
			fmt.Fprintf(cmd.ErrOrStderr(), "warning: could not read master context: %v\n", err)
			systemPrompt = "You are the master agent coordinating a swarm session. Use swarm commands to spawn and manage worker agents."
		} else {
			systemPrompt = string(content)
		}
	} else {
		contextPath := context.GetWorkerContextPath(cfg, session.ID, agent.ID)
		content, err := os.ReadFile(contextPath)
		if err != nil {
			fmt.Fprintf(cmd.ErrOrStderr(), "warning: could not read worker context: %v\n", err)
			systemPrompt = fmt.Sprintf("You are worker agent '%s'. Your task: %s", alias, agent.Task)
		} else {
			systemPrompt = string(content)
		}
	}

	task := agent.Task
	if alias == "master" && task == "" {
		task = "You are the master agent. Wait for human instructions or review the session status with 'swarm status'."
	}

	if err := tmuxMgr.StartClaudeInPane(pane, task, agent.Model, systemPrompt); err != nil {
		return fmt.Errorf("start claude: %w", err)
	}

	if err := database.UpdateAgentStatus(agent.ID, types.AgentStatusRunning); err != nil {
		fmt.Fprintf(cmd.ErrOrStderr(), "warning: failed to update agent status: %v\n", err)
	}

	fmt.Printf("Started Claude in %s's pane.\n", alias)
	fmt.Printf("  Task: %s\n", task)
	fmt.Printf("  Model: %s\n", agent.Model)

	return nil
}
