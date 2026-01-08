package db

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/Joe-Degs/swarm/internal/types"
)

func (db *DB) CreatePlan(p *types.Plan) error {
	tasksJSON, err := json.Marshal(p.Tasks)
	if err != nil {
		return fmt.Errorf("marshal tasks: %w", err)
	}

	var criteriaJSON []byte
	if len(p.SuccessCriteria) > 0 {
		criteriaJSON, err = json.Marshal(p.SuccessCriteria)
		if err != nil {
			return fmt.Errorf("marshal criteria: %w", err)
		}
	}

	var version int
	err = db.conn.QueryRow(
		"SELECT COALESCE(MAX(version), 0) + 1 FROM plans WHERE session_id = ?",
		p.SessionID,
	).Scan(&version)
	if err != nil {
		return fmt.Errorf("get next version: %w", err)
	}
	p.Version = version

	result, err := db.conn.Exec(`
		INSERT INTO plans (session_id, version, author, parent_version, title, description, success_criteria, tasks, change_summary)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		p.SessionID, p.Version, p.Author, p.ParentVersion, p.Title, p.Description,
		string(criteriaJSON), string(tasksJSON), p.ChangeSummary,
	)
	if err != nil {
		return fmt.Errorf("insert plan: %w", err)
	}

	id, err := result.LastInsertId()
	if err == nil {
		p.ID = id
	}
	return nil
}

func (db *DB) GetLatestPlan(sessionID string) (*types.Plan, error) {
	row := db.conn.QueryRow(`
		SELECT id, timestamp, session_id, version, author, parent_version, title, description, success_criteria, tasks, change_summary
		FROM plans WHERE session_id = ? ORDER BY version DESC LIMIT 1`, sessionID)
	return scanPlan(row)
}

func (db *DB) GetPlanByVersion(sessionID string, version int) (*types.Plan, error) {
	row := db.conn.QueryRow(`
		SELECT id, timestamp, session_id, version, author, parent_version, title, description, success_criteria, tasks, change_summary
		FROM plans WHERE session_id = ? AND version = ?`, sessionID, version)
	return scanPlan(row)
}

func (db *DB) ListPlanVersions(sessionID string) ([]*types.Plan, error) {
	rows, err := db.conn.Query(`
		SELECT id, timestamp, session_id, version, author, parent_version, title, description, success_criteria, tasks, change_summary
		FROM plans WHERE session_id = ? ORDER BY version DESC`, sessionID)
	if err != nil {
		return nil, fmt.Errorf("query plans: %w", err)
	}
	defer rows.Close()

	var plans []*types.Plan
	for rows.Next() {
		p, err := scanPlanRows(rows)
		if err != nil {
			return nil, err
		}
		plans = append(plans, p)
	}
	return plans, rows.Err()
}

func (db *DB) GetLatestPlanVersion(sessionID string) (int, error) {
	var version int
	err := db.conn.QueryRow(
		"SELECT COALESCE(MAX(version), 0) FROM plans WHERE session_id = ?",
		sessionID,
	).Scan(&version)
	if err != nil {
		return 0, fmt.Errorf("get latest version: %w", err)
	}
	return version, nil
}

func scanPlan(row *sql.Row) (*types.Plan, error) {
	var p types.Plan
	var timestampStr string
	var parentVersion sql.NullInt64
	var description, criteriaJSON, tasksJSON, changeSummary sql.NullString

	err := row.Scan(
		&p.ID, &timestampStr, &p.SessionID, &p.Version, &p.Author,
		&parentVersion, &p.Title, &description, &criteriaJSON, &tasksJSON, &changeSummary,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("scan plan: %w", err)
	}

	if t, err := time.Parse(time.RFC3339Nano, timestampStr); err == nil {
		p.Timestamp = t
	}
	if parentVersion.Valid {
		v := int(parentVersion.Int64)
		p.ParentVersion = &v
	}
	p.Description = description.String
	p.ChangeSummary = changeSummary.String

	if criteriaJSON.Valid && criteriaJSON.String != "" {
		json.Unmarshal([]byte(criteriaJSON.String), &p.SuccessCriteria)
	}
	if tasksJSON.Valid && tasksJSON.String != "" {
		json.Unmarshal([]byte(tasksJSON.String), &p.Tasks)
	}

	return &p, nil
}

func scanPlanRows(rows *sql.Rows) (*types.Plan, error) {
	var p types.Plan
	var timestampStr string
	var parentVersion sql.NullInt64
	var description, criteriaJSON, tasksJSON, changeSummary sql.NullString

	err := rows.Scan(
		&p.ID, &timestampStr, &p.SessionID, &p.Version, &p.Author,
		&parentVersion, &p.Title, &description, &criteriaJSON, &tasksJSON, &changeSummary,
	)
	if err != nil {
		return nil, fmt.Errorf("scan plan row: %w", err)
	}

	if t, err := time.Parse(time.RFC3339Nano, timestampStr); err == nil {
		p.Timestamp = t
	}
	if parentVersion.Valid {
		v := int(parentVersion.Int64)
		p.ParentVersion = &v
	}
	p.Description = description.String
	p.ChangeSummary = changeSummary.String

	if criteriaJSON.Valid && criteriaJSON.String != "" {
		json.Unmarshal([]byte(criteriaJSON.String), &p.SuccessCriteria)
	}
	if tasksJSON.Valid && tasksJSON.String != "" {
		json.Unmarshal([]byte(tasksJSON.String), &p.Tasks)
	}

	return &p, nil
}
