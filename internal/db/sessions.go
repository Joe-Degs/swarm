package db

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/Joe-Degs/swarm/internal/types"
)

func (db *DB) CreateSession(s *types.Session) error {
	configJSON := ""
	if s.Config != nil {
		configJSON = s.Config.ToJSON()
	}

	_, err := db.conn.Exec(`
		INSERT INTO sessions (id, name, tmux_session, working_dir, status, config)
		VALUES (?, ?, ?, ?, ?, ?)`,
		s.ID, s.Name, s.TmuxSession, s.WorkingDir, s.Status, configJSON,
	)
	if err != nil {
		return fmt.Errorf("insert session: %w", err)
	}
	return nil
}

func (db *DB) GetSession(id string) (*types.Session, error) {
	row := db.conn.QueryRow(`
		SELECT id, name, tmux_session, working_dir, status, created_at, stopped_at, config
		FROM sessions WHERE id = ?`, id)
	return scanSession(row)
}

func (db *DB) GetSessionByName(name string) (*types.Session, error) {
	row := db.conn.QueryRow(`
		SELECT id, name, tmux_session, working_dir, status, created_at, stopped_at, config
		FROM sessions WHERE name = ?`, name)
	return scanSession(row)
}

func (db *DB) ListSessions() ([]*types.Session, error) {
	rows, err := db.conn.Query(`
		SELECT id, name, tmux_session, working_dir, status, created_at, stopped_at, config
		FROM sessions ORDER BY created_at DESC`)
	if err != nil {
		return nil, fmt.Errorf("query sessions: %w", err)
	}
	defer rows.Close()

	var sessions []*types.Session
	for rows.Next() {
		s, err := scanSessionRows(rows)
		if err != nil {
			return nil, err
		}
		sessions = append(sessions, s)
	}
	return sessions, rows.Err()
}

func (db *DB) UpdateSessionStatus(id string, status types.SessionStatus) error {
	var stoppedAt interface{}
	if status == types.SessionStatusStopped || status == types.SessionStatusDestroyed {
		stoppedAt = time.Now().UTC().Format(time.RFC3339Nano)
	}

	_, err := db.conn.Exec(`
		UPDATE sessions SET status = ?, stopped_at = ? WHERE id = ?`,
		status, stoppedAt, id)
	if err != nil {
		return fmt.Errorf("update session status: %w", err)
	}
	return nil
}

func (db *DB) DeleteSession(id string) error {
	_, err := db.conn.Exec("DELETE FROM sessions WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("delete session: %w", err)
	}
	return nil
}

func scanSession(row *sql.Row) (*types.Session, error) {
	var s types.Session
	var tmuxSession, workingDir, configJSON sql.NullString
	var stoppedAt sql.NullString
	var createdAtStr string

	err := row.Scan(
		&s.ID, &s.Name, &tmuxSession, &workingDir,
		&s.Status, &createdAtStr, &stoppedAt, &configJSON,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("scan session: %w", err)
	}

	s.TmuxSession = tmuxSession.String
	s.WorkingDir = workingDir.String
	s.Config = types.SessionConfigFromJSON(configJSON.String)

	if t, err := time.Parse(time.RFC3339Nano, createdAtStr); err == nil {
		s.CreatedAt = t
	}
	if stoppedAt.Valid {
		if t, err := time.Parse(time.RFC3339Nano, stoppedAt.String); err == nil {
			s.StoppedAt = &t
		}
	}

	return &s, nil
}

func scanSessionRows(rows *sql.Rows) (*types.Session, error) {
	var s types.Session
	var tmuxSession, workingDir, configJSON sql.NullString
	var stoppedAt sql.NullString
	var createdAtStr string

	err := rows.Scan(
		&s.ID, &s.Name, &tmuxSession, &workingDir,
		&s.Status, &createdAtStr, &stoppedAt, &configJSON,
	)
	if err != nil {
		return nil, fmt.Errorf("scan session row: %w", err)
	}

	s.TmuxSession = tmuxSession.String
	s.WorkingDir = workingDir.String
	s.Config = types.SessionConfigFromJSON(configJSON.String)

	if t, err := time.Parse(time.RFC3339Nano, createdAtStr); err == nil {
		s.CreatedAt = t
	}
	if stoppedAt.Valid {
		if t, err := time.Parse(time.RFC3339Nano, stoppedAt.String); err == nil {
			s.StoppedAt = &t
		}
	}

	return &s, nil
}
