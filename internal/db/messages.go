package db

import (
	"fmt"
	"time"

	"github.com/Joe-Degs/swarm/internal/types"
)

func (db *DB) InsertMessage(m *types.Message) error {
	result, err := db.conn.Exec(`
		INSERT INTO messages (session_id, agent_id, type, content, metadata)
		VALUES (?, ?, ?, ?, ?)`,
		m.SessionID, m.AgentID, m.Type, m.Content, m.Metadata,
	)
	if err != nil {
		return fmt.Errorf("insert message: %w", err)
	}

	id, err := result.LastInsertId()
	if err == nil {
		m.ID = id
	}
	return nil
}

type MessageFilter struct {
	SessionID string
	AgentID   string
	Type      types.MessageType
	Since     time.Time
	Limit     int
}

func (db *DB) QueryMessages(f MessageFilter) ([]*types.Message, error) {
	query := "SELECT id, timestamp, session_id, agent_id, type, content, metadata FROM messages WHERE 1=1"
	args := []interface{}{}

	if f.SessionID != "" {
		query += " AND session_id = ?"
		args = append(args, f.SessionID)
	}
	if f.AgentID != "" {
		query += " AND agent_id = ?"
		args = append(args, f.AgentID)
	}
	if f.Type != "" {
		query += " AND type = ?"
		args = append(args, f.Type)
	}
	if !f.Since.IsZero() {
		query += " AND timestamp >= ?"
		args = append(args, f.Since.Format(time.RFC3339Nano))
	}

	query += " ORDER BY timestamp DESC"

	if f.Limit > 0 {
		query += " LIMIT ?"
		args = append(args, f.Limit)
	}

	rows, err := db.conn.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("query messages: %w", err)
	}
	defer rows.Close()

	var messages []*types.Message
	for rows.Next() {
		var m types.Message
		var timestampStr string
		var metadata *string

		err := rows.Scan(&m.ID, &timestampStr, &m.SessionID, &m.AgentID, &m.Type, &m.Content, &metadata)
		if err != nil {
			return nil, fmt.Errorf("scan message: %w", err)
		}

		if t, err := time.Parse(time.RFC3339Nano, timestampStr); err == nil {
			m.Timestamp = t
		}
		if metadata != nil {
			m.Metadata = *metadata
		}

		messages = append(messages, &m)
	}

	return messages, rows.Err()
}

func (db *DB) CountMessagesBySession(sessionID string) (int, error) {
	var count int
	err := db.conn.QueryRow("SELECT COUNT(*) FROM messages WHERE session_id = ?", sessionID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("count messages: %w", err)
	}
	return count, nil
}
