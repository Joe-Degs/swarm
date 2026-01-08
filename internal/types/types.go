package types

import (
	"encoding/json"
	"time"
)

type SessionStatus string

const (
	SessionStatusActive    SessionStatus = "active"
	SessionStatusStopped   SessionStatus = "stopped"
	SessionStatusDestroyed SessionStatus = "destroyed"
)

type AgentStatus string

const (
	AgentStatusRunning AgentStatus = "running"
	AgentStatusStopped AgentStatus = "stopped"
	AgentStatusFailed  AgentStatus = "failed"
	AgentStatusIdle    AgentStatus = "idle"
)

type TaskStatus string

const (
	TaskStatusPending    TaskStatus = "pending"
	TaskStatusInProgress TaskStatus = "in_progress"
	TaskStatusDone       TaskStatus = "done"
	TaskStatusBlocked    TaskStatus = "blocked"
)

type MessageType string

const (
	MessageTypeCheckpoint   MessageType = "checkpoint"
	MessageTypeQuery        MessageType = "query"
	MessageTypeResponse     MessageType = "response"
	MessageTypeDirective    MessageType = "directive"
	MessageTypeHuman        MessageType = "human"
	MessageTypeSystem       MessageType = "system"
	MessageTypeTaskStarted  MessageType = "task_started"
	MessageTypeTaskComplete MessageType = "task_complete"
	MessageTypeTaskVerified MessageType = "task_verified"
	MessageTypeTaskBlocked  MessageType = "task_blocked"
	MessageTypeTaskAssigned MessageType = "task_assigned"
	MessageTypePlanUpdated  MessageType = "plan_updated"
	MessageTypeToolUse      MessageType = "tool_use"
)

type Session struct {
	ID          string         `json:"id"`
	Name        string         `json:"name"`
	TmuxSession string         `json:"tmux_session"`
	WorkingDir  string         `json:"working_dir"`
	Status      SessionStatus  `json:"status"`
	CreatedAt   time.Time      `json:"created_at"`
	StoppedAt   *time.Time     `json:"stopped_at,omitempty"`
	Config      *SessionConfig `json:"config,omitempty"`
}

type SessionConfig struct {
	DefaultModel string   `json:"default_model,omitempty"`
	Autonomy     string   `json:"autonomy,omitempty"`
	UseWorktrees bool     `json:"use_worktrees,omitempty"`
	MaxWorkers   int      `json:"max_workers,omitempty"`
	SensitiveOps []string `json:"sensitive_operations,omitempty"`
}

type Agent struct {
	ID                 string      `json:"id"`
	Alias              string      `json:"alias"`
	SessionID          string      `json:"session_id"`
	PaneID             string      `json:"pane_id,omitempty"`
	Task               string      `json:"task,omitempty"`
	WorkingDir         string      `json:"working_dir,omitempty"`
	Branch             string      `json:"branch,omitempty"`
	Model              string      `json:"model"`
	Status             AgentStatus `json:"status"`
	CurrentPlanVersion *int        `json:"current_plan_version,omitempty"`
	CurrentTaskID      string      `json:"current_task_id,omitempty"`
	CreatedAt          time.Time   `json:"created_at"`
	StoppedAt          *time.Time  `json:"stopped_at,omitempty"`
	LastMessageAt      *time.Time  `json:"last_message_at,omitempty"`
	LastPlanReadAt     *time.Time  `json:"last_plan_read_at,omitempty"`
}

type Message struct {
	ID        int64       `json:"id"`
	Timestamp time.Time   `json:"timestamp"`
	SessionID string      `json:"session_id"`
	AgentID   string      `json:"agent_id"`
	Type      MessageType `json:"type"`
	Content   string      `json:"content"`
	Metadata  string      `json:"metadata,omitempty"`
}

type Plan struct {
	ID              int64       `json:"id"`
	Timestamp       time.Time   `json:"timestamp"`
	SessionID       string      `json:"session_id"`
	Version         int         `json:"version"`
	Author          string      `json:"author"`
	ParentVersion   *int        `json:"parent_version,omitempty"`
	Title           string      `json:"title"`
	Description     string      `json:"description,omitempty"`
	SuccessCriteria []Criterion `json:"success_criteria,omitempty"`
	Tasks           []Task      `json:"tasks"`
	ChangeSummary   string      `json:"change_summary,omitempty"`
}

type Task struct {
	ID            string     `json:"id"`
	Description   string     `json:"description"`
	Dependencies  []string   `json:"dependencies,omitempty"`
	AssignedTo    string     `json:"assigned_to,omitempty"`
	Status        TaskStatus `json:"status"`
	Branch        string     `json:"branch,omitempty"`
	WorktreePath  string     `json:"worktree_path,omitempty"`
	CompletedBy   string     `json:"completed_by,omitempty"`
	VerifiedBy    string     `json:"verified_by,omitempty"`
	BlockedReason string     `json:"blocked_reason,omitempty"`
	Notes         string     `json:"notes,omitempty"`
}

type Criterion struct {
	ID          string `json:"id"`
	Description string `json:"description"`
	Met         bool   `json:"met"`
	VerifiedBy  string `json:"verified_by,omitempty"`
}

func (s *SessionConfig) ToJSON() string {
	if s == nil {
		return ""
	}
	b, _ := json.Marshal(s)
	return string(b)
}

func SessionConfigFromJSON(data string) *SessionConfig {
	if data == "" {
		return nil
	}
	var cfg SessionConfig
	if err := json.Unmarshal([]byte(data), &cfg); err != nil {
		return nil
	}
	return &cfg
}
