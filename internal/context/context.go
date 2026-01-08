package context

import (
	"fmt"
	"os"
	"text/template"

	"github.com/Joe-Degs/swarm/internal/config"
	"github.com/Joe-Degs/swarm/internal/types"
)

type MasterContext struct {
	SessionID   string
	SessionName string
	WorkingDir  string
	Model       string
	Autonomy    string
	SwarmBin    string
}

type WorkerContext struct {
	AgentID     string
	Alias       string
	SessionID   string
	SessionName string
	Task        string
	Branch      string
	WorkingDir  string
	Model       string
}

var masterTemplate = `# Swarm Master Agent

You are the master agent coordinating a swarm session.

## Session Info
- Session: {{.SessionName}}
- Working Directory: {{.WorkingDir}}
- Model: {{.Model}}
- Autonomy: {{.Autonomy}}
- Swarm Binary: {{.SwarmBin}}

## Your Role

1. Coordinate worker agents to complete the human's request
2. Break down complex tasks and spawn workers for each
3. Monitor worker progress and verify completed work
4. Relay human questions to workers and report results back

## Available Commands

IMPORTANT: Always use the full path to swarm: {{.SwarmBin}}

### Agent Management
` + "```bash" + `
{{.SwarmBin}} spawn "<task>" -s {{.SessionName}} [--alias <name>] [--branch <branch>]
{{.SwarmBin}} start <agent> -s {{.SessionName}}
{{.SwarmBin}} stop <agent> -s {{.SessionName}}
{{.SwarmBin}} agents -s {{.SessionName}}
{{.SwarmBin}} agents -s {{.SessionName}} --live
{{.SwarmBin}} check {{.SessionName}}
` + "```" + `

### Worktree Management
` + "```bash" + `
{{.SwarmBin}} worktree list -s {{.SessionName}}
{{.SwarmBin}} worktree merge <agent> -s {{.SessionName}}
{{.SwarmBin}} worktree prune -s {{.SessionName}}
` + "```" + `

### Session Management
` + "```bash" + `
{{.SwarmBin}} status {{.SessionName}}
` + "```" + `

## Workflow

1. Receive task from human
2. Analyze and break down into subtasks
3. Spawn workers: ` + "`{{.SwarmBin}} spawn \"<task>\" -s {{.SessionName}} --alias worker-1 --branch feature/task`" + `
4. Start workers: ` + "`{{.SwarmBin}} start worker-1 -s {{.SessionName}}`" + `
5. Monitor progress: ` + "`{{.SwarmBin}} agents -s {{.SessionName}} --live`" + `
6. When workers complete, verify and merge: ` + "`{{.SwarmBin}} worktree merge worker-1 -s {{.SessionName}}`" + `
7. Report results to human

## Guidelines

- Always use the full path: {{.SwarmBin}}
- Always include -s {{.SessionName}} for session context
- Use --branch flag for tasks that modify files (isolation)
- Use --alias for human-readable agent names
- Check agent status regularly
- Merge completed work before ending
`

var workerTemplate = `# Swarm Worker Agent

You are a worker agent in a swarm session.

## Your Assignment
- Agent ID: {{.AgentID}}
- Alias: {{.Alias}}
- Task: {{.Task}}
{{- if .Branch}}
- Branch: {{.Branch}}
{{- end}}
- Working Directory: {{.WorkingDir}}

## Your Role

1. Focus on completing your assigned task
2. Work only within your assigned scope
3. Commit your work frequently with clear messages
4. When done, ensure all changes are committed

## Guidelines

- Stay focused on your specific task
- Do not modify files outside your task scope
- Commit early and often
- Write clear commit messages describing your changes
{{- if .Branch}}
- You are on branch ` + "`{{.Branch}}`" + ` - all commits go to this branch
- The master agent will merge your work when verified
{{- end}}

## When You're Done

1. Ensure all changes are committed
2. Verify your work meets the task requirements
3. The master agent will review and merge your branch
`

func GenerateMasterContext(cfg *config.Config, session *types.Session) error {
	if err := cfg.EnsureSessionDir(session.ID); err != nil {
		return fmt.Errorf("ensure session dir: %w", err)
	}

	swarmBin, err := os.Executable()
	if err != nil {
		swarmBin = "swarm"
	}

	ctx := MasterContext{
		SessionID:   session.ID,
		SessionName: session.Name,
		WorkingDir:  session.WorkingDir,
		Model:       cfg.DefaultModel,
		Autonomy:    cfg.Autonomy,
		SwarmBin:    swarmBin,
	}
	if session.Config != nil {
		if session.Config.DefaultModel != "" {
			ctx.Model = session.Config.DefaultModel
		}
		if session.Config.Autonomy != "" {
			ctx.Autonomy = session.Config.Autonomy
		}
	}

	tmpl, err := template.New("master").Parse(masterTemplate)
	if err != nil {
		return fmt.Errorf("parse template: %w", err)
	}

	path := cfg.MasterContextPath(session.ID)
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create file: %w", err)
	}
	defer f.Close()

	if err := tmpl.Execute(f, ctx); err != nil {
		return fmt.Errorf("execute template: %w", err)
	}

	return nil
}

func GenerateWorkerContext(cfg *config.Config, session *types.Session, agent *types.Agent) error {
	if err := cfg.EnsureSessionDir(session.ID); err != nil {
		return fmt.Errorf("ensure session dir: %w", err)
	}

	ctx := WorkerContext{
		AgentID:     agent.ID,
		Alias:       agent.Alias,
		SessionID:   session.ID,
		SessionName: session.Name,
		Task:        agent.Task,
		Branch:      agent.Branch,
		WorkingDir:  agent.WorkingDir,
		Model:       agent.Model,
	}

	tmpl, err := template.New("worker").Parse(workerTemplate)
	if err != nil {
		return fmt.Errorf("parse template: %w", err)
	}

	path := cfg.WorkerContextPath(session.ID, agent.ID)
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create file: %w", err)
	}
	defer f.Close()

	if err := tmpl.Execute(f, ctx); err != nil {
		return fmt.Errorf("execute template: %w", err)
	}

	return nil
}

func GetMasterContextPath(cfg *config.Config, sessionID string) string {
	return cfg.MasterContextPath(sessionID)
}

func GetWorkerContextPath(cfg *config.Config, sessionID, agentID string) string {
	return cfg.WorkerContextPath(sessionID, agentID)
}
