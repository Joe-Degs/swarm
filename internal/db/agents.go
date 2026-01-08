package db

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/Joe-Degs/swarm/internal/types"
)

func (db *DB) CreateAgent(a *types.Agent) error {
	_, err := db.conn.Exec(`
		INSERT INTO agents (id, alias, session_id, pane_id, task, working_dir, branch, model, status)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		a.ID, a.Alias, a.SessionID, a.PaneID, a.Task, a.WorkingDir, a.Branch, a.Model, a.Status,
	)
	if err != nil {
		return fmt.Errorf("insert agent: %w", err)
	}
	return nil
}

func (db *DB) GetAgent(id string) (*types.Agent, error) {
	row := db.conn.QueryRow(`
		SELECT id, alias, session_id, pane_id, task, working_dir, branch, model, status,
		       current_plan_version, current_task_id, created_at, stopped_at,
		       last_message_at, last_plan_read_at
		FROM agents WHERE id = ?`, id)
	return scanAgent(row)
}

func (db *DB) GetAgentByAlias(sessionID, alias string) (*types.Agent, error) {
	row := db.conn.QueryRow(`
		SELECT id, alias, session_id, pane_id, task, working_dir, branch, model, status,
		       current_plan_version, current_task_id, created_at, stopped_at,
		       last_message_at, last_plan_read_at
		FROM agents WHERE session_id = ? AND alias = ?`, sessionID, alias)
	return scanAgent(row)
}

func (db *DB) ListAgentsBySession(sessionID string) ([]*types.Agent, error) {
	rows, err := db.conn.Query(`
		SELECT id, alias, session_id, pane_id, task, working_dir, branch, model, status,
		       current_plan_version, current_task_id, created_at, stopped_at,
		       last_message_at, last_plan_read_at
		FROM agents WHERE session_id = ? ORDER BY created_at DESC`, sessionID)
	if err != nil {
		return nil, fmt.Errorf("query agents: %w", err)
	}
	defer rows.Close()

	var agents []*types.Agent
	for rows.Next() {
		a, err := scanAgentRows(rows)
		if err != nil {
			return nil, err
		}
		agents = append(agents, a)
	}
	return agents, rows.Err()
}

func (db *DB) UpdateAgentStatus(id string, status types.AgentStatus) error {
	var stoppedAt interface{}
	if status == types.AgentStatusStopped || status == types.AgentStatusFailed {
		stoppedAt = time.Now().UTC().Format(time.RFC3339Nano)
	}

	_, err := db.conn.Exec(`
		UPDATE agents SET status = ?, stopped_at = ? WHERE id = ?`,
		status, stoppedAt, id)
	if err != nil {
		return fmt.Errorf("update agent status: %w", err)
	}
	return nil
}

func (db *DB) UpdateAgentPaneID(id, paneID string) error {
	_, err := db.conn.Exec(`UPDATE agents SET pane_id = ? WHERE id = ?`, paneID, id)
	if err != nil {
		return fmt.Errorf("update agent pane_id: %w", err)
	}
	return nil
}

func (db *DB) DeleteAgent(id string) error {
	_, err := db.conn.Exec("DELETE FROM agents WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("delete agent: %w", err)
	}
	return nil
}

func (db *DB) CountAgentsBySession(sessionID string) (int, error) {
	var count int
	err := db.conn.QueryRow("SELECT COUNT(*) FROM agents WHERE session_id = ?", sessionID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("count agents: %w", err)
	}
	return count, nil
}

func scanAgent(row *sql.Row) (*types.Agent, error) {
	var a types.Agent
	var paneID, task, workingDir, branch, currentTaskID sql.NullString
	var currentPlanVersion sql.NullInt64
	var createdAtStr string
	var stoppedAt, lastMessageAt, lastPlanReadAt sql.NullString

	err := row.Scan(
		&a.ID, &a.Alias, &a.SessionID, &paneID, &task, &workingDir, &branch,
		&a.Model, &a.Status, &currentPlanVersion, &currentTaskID,
		&createdAtStr, &stoppedAt, &lastMessageAt, &lastPlanReadAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("scan agent: %w", err)
	}

	a.PaneID = paneID.String
	a.Task = task.String
	a.WorkingDir = workingDir.String
	a.Branch = branch.String
	a.CurrentTaskID = currentTaskID.String

	if currentPlanVersion.Valid {
		v := int(currentPlanVersion.Int64)
		a.CurrentPlanVersion = &v
	}

	if t, err := time.Parse(time.RFC3339Nano, createdAtStr); err == nil {
		a.CreatedAt = t
	}
	if stoppedAt.Valid {
		if t, err := time.Parse(time.RFC3339Nano, stoppedAt.String); err == nil {
			a.StoppedAt = &t
		}
	}
	if lastMessageAt.Valid {
		if t, err := time.Parse(time.RFC3339Nano, lastMessageAt.String); err == nil {
			a.LastMessageAt = &t
		}
	}
	if lastPlanReadAt.Valid {
		if t, err := time.Parse(time.RFC3339Nano, lastPlanReadAt.String); err == nil {
			a.LastPlanReadAt = &t
		}
	}

	return &a, nil
}

func scanAgentRows(rows *sql.Rows) (*types.Agent, error) {
	var a types.Agent
	var paneID, task, workingDir, branch, currentTaskID sql.NullString
	var currentPlanVersion sql.NullInt64
	var createdAtStr string
	var stoppedAt, lastMessageAt, lastPlanReadAt sql.NullString

	err := rows.Scan(
		&a.ID, &a.Alias, &a.SessionID, &paneID, &task, &workingDir, &branch,
		&a.Model, &a.Status, &currentPlanVersion, &currentTaskID,
		&createdAtStr, &stoppedAt, &lastMessageAt, &lastPlanReadAt,
	)
	if err != nil {
		return nil, fmt.Errorf("scan agent row: %w", err)
	}

	a.PaneID = paneID.String
	a.Task = task.String
	a.WorkingDir = workingDir.String
	a.Branch = branch.String
	a.CurrentTaskID = currentTaskID.String

	if currentPlanVersion.Valid {
		v := int(currentPlanVersion.Int64)
		a.CurrentPlanVersion = &v
	}

	if t, err := time.Parse(time.RFC3339Nano, createdAtStr); err == nil {
		a.CreatedAt = t
	}
	if stoppedAt.Valid {
		if t, err := time.Parse(time.RFC3339Nano, stoppedAt.String); err == nil {
			a.StoppedAt = &t
		}
	}
	if lastMessageAt.Valid {
		if t, err := time.Parse(time.RFC3339Nano, lastMessageAt.String); err == nil {
			a.LastMessageAt = &t
		}
	}
	if lastPlanReadAt.Valid {
		if t, err := time.Parse(time.RFC3339Nano, lastPlanReadAt.String); err == nil {
			a.LastPlanReadAt = &t
		}
	}

	return &a, nil
}
