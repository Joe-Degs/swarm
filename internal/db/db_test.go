package db

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Joe-Degs/swarm/internal/types"
)

func setupTestDB(t *testing.T) (*DB, func()) {
	t.Helper()

	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	db, err := New(dbPath)
	if err != nil {
		t.Fatalf("failed to create test db: %v", err)
	}

	cleanup := func() {
		db.Close()
		os.RemoveAll(tmpDir)
	}

	return db, cleanup
}

func TestNewDB(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	if db.Path() == "" {
		t.Error("expected db path to be set")
	}

	if db.Conn() == nil {
		t.Error("expected db connection to be set")
	}
}

func TestSessionCRUD(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	session := &types.Session{
		ID:          "test-session-id",
		Name:        "test-session",
		TmuxSession: "swarm-test",
		WorkingDir:  "/tmp/test",
		Status:      types.SessionStatusActive,
		CreatedAt:   time.Now().UTC(),
	}

	if err := db.CreateSession(session); err != nil {
		t.Fatalf("CreateSession failed: %v", err)
	}

	got, err := db.GetSession(session.ID)
	if err != nil {
		t.Fatalf("GetSession failed: %v", err)
	}
	if got == nil {
		t.Fatal("expected session, got nil")
	}
	if got.Name != session.Name {
		t.Errorf("expected name %q, got %q", session.Name, got.Name)
	}

	gotByName, err := db.GetSessionByName(session.Name)
	if err != nil {
		t.Fatalf("GetSessionByName failed: %v", err)
	}
	if gotByName == nil {
		t.Fatal("expected session by name, got nil")
	}
	if gotByName.ID != session.ID {
		t.Errorf("expected id %q, got %q", session.ID, gotByName.ID)
	}

	sessions, err := db.ListSessions()
	if err != nil {
		t.Fatalf("ListSessions failed: %v", err)
	}
	if len(sessions) != 1 {
		t.Errorf("expected 1 session, got %d", len(sessions))
	}

	if err := db.UpdateSessionStatus(session.ID, types.SessionStatusStopped); err != nil {
		t.Fatalf("UpdateSessionStatus failed: %v", err)
	}

	updated, _ := db.GetSession(session.ID)
	if updated.Status != types.SessionStatusStopped {
		t.Errorf("expected status %q, got %q", types.SessionStatusStopped, updated.Status)
	}

	if err := db.DeleteSession(session.ID); err != nil {
		t.Fatalf("DeleteSession failed: %v", err)
	}

	deleted, _ := db.GetSession(session.ID)
	if deleted != nil {
		t.Error("expected session to be deleted")
	}
}

func TestAgentCRUD(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	session := &types.Session{
		ID:          "test-session-id",
		Name:        "test-session",
		TmuxSession: "swarm-test",
		WorkingDir:  "/tmp/test",
		Status:      types.SessionStatusActive,
		CreatedAt:   time.Now().UTC(),
	}
	if err := db.CreateSession(session); err != nil {
		t.Fatalf("CreateSession failed: %v", err)
	}

	agent := &types.Agent{
		ID:         "test-agent-id",
		Alias:      "master",
		SessionID:  session.ID,
		Task:       "implement feature",
		WorkingDir: "/tmp/test",
		Model:      "sonnet",
		Status:     types.AgentStatusRunning,
		CreatedAt:  time.Now().UTC(),
	}

	if err := db.CreateAgent(agent); err != nil {
		t.Fatalf("CreateAgent failed: %v", err)
	}

	got, err := db.GetAgent(agent.ID)
	if err != nil {
		t.Fatalf("GetAgent failed: %v", err)
	}
	if got == nil {
		t.Fatal("expected agent, got nil")
	}
	if got.Alias != agent.Alias {
		t.Errorf("expected alias %q, got %q", agent.Alias, got.Alias)
	}

	gotByAlias, err := db.GetAgentByAlias(session.ID, "master")
	if err != nil {
		t.Fatalf("GetAgentByAlias failed: %v", err)
	}
	if gotByAlias == nil {
		t.Fatal("expected agent by alias, got nil")
	}

	agents, err := db.ListAgentsBySession(session.ID)
	if err != nil {
		t.Fatalf("ListAgentsBySession failed: %v", err)
	}
	if len(agents) != 1 {
		t.Errorf("expected 1 agent, got %d", len(agents))
	}

	count, err := db.CountAgentsBySession(session.ID)
	if err != nil {
		t.Fatalf("CountAgentsBySession failed: %v", err)
	}
	if count != 1 {
		t.Errorf("expected count 1, got %d", count)
	}

	if err := db.UpdateAgentStatus(agent.ID, types.AgentStatusStopped); err != nil {
		t.Fatalf("UpdateAgentStatus failed: %v", err)
	}

	updated, _ := db.GetAgent(agent.ID)
	if updated.Status != types.AgentStatusStopped {
		t.Errorf("expected status %q, got %q", types.AgentStatusStopped, updated.Status)
	}

	if err := db.DeleteAgent(agent.ID); err != nil {
		t.Fatalf("DeleteAgent failed: %v", err)
	}
}

func TestMessageOperations(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	session := &types.Session{
		ID:          "test-session-id",
		Name:        "test-session",
		TmuxSession: "swarm-test",
		WorkingDir:  "/tmp/test",
		Status:      types.SessionStatusActive,
		CreatedAt:   time.Now().UTC(),
	}
	if err := db.CreateSession(session); err != nil {
		t.Fatalf("CreateSession failed: %v", err)
	}

	msg := &types.Message{
		SessionID: session.ID,
		AgentID:   "test-agent",
		Type:      types.MessageTypeCheckpoint,
		Content:   "test checkpoint message",
	}

	if err := db.InsertMessage(msg); err != nil {
		t.Fatalf("InsertMessage failed: %v", err)
	}

	if msg.ID == 0 {
		t.Error("expected message ID to be set")
	}

	messages, err := db.QueryMessages(MessageFilter{
		SessionID: session.ID,
	})
	if err != nil {
		t.Fatalf("QueryMessages failed: %v", err)
	}
	if len(messages) != 1 {
		t.Errorf("expected 1 message, got %d", len(messages))
	}

	count, err := db.CountMessagesBySession(session.ID)
	if err != nil {
		t.Fatalf("CountMessagesBySession failed: %v", err)
	}
	if count != 1 {
		t.Errorf("expected count 1, got %d", count)
	}

	filtered, err := db.QueryMessages(MessageFilter{
		SessionID: session.ID,
		Type:      types.MessageTypeCheckpoint,
	})
	if err != nil {
		t.Fatalf("QueryMessages with filter failed: %v", err)
	}
	if len(filtered) != 1 {
		t.Errorf("expected 1 filtered message, got %d", len(filtered))
	}

	empty, err := db.QueryMessages(MessageFilter{
		SessionID: session.ID,
		Type:      types.MessageTypeQuery,
	})
	if err != nil {
		t.Fatalf("QueryMessages with non-matching filter failed: %v", err)
	}
	if len(empty) != 0 {
		t.Errorf("expected 0 messages, got %d", len(empty))
	}
}

func TestPlanOperations(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	session := &types.Session{
		ID:          "test-session-id",
		Name:        "test-session",
		TmuxSession: "swarm-test",
		WorkingDir:  "/tmp/test",
		Status:      types.SessionStatusActive,
		CreatedAt:   time.Now().UTC(),
	}
	if err := db.CreateSession(session); err != nil {
		t.Fatalf("CreateSession failed: %v", err)
	}

	plan := &types.Plan{
		SessionID: session.ID,
		Author:    "master",
		Title:     "Test Plan",
		Tasks: []types.Task{
			{ID: "task-1", Description: "First task", Status: types.TaskStatusPending},
			{ID: "task-2", Description: "Second task", Status: types.TaskStatusPending},
		},
	}

	if err := db.CreatePlan(plan); err != nil {
		t.Fatalf("CreatePlan failed: %v", err)
	}

	if plan.Version != 1 {
		t.Errorf("expected version 1, got %d", plan.Version)
	}

	got, err := db.GetLatestPlan(session.ID)
	if err != nil {
		t.Fatalf("GetLatestPlan failed: %v", err)
	}
	if got == nil {
		t.Fatal("expected plan, got nil")
	}
	if got.Title != plan.Title {
		t.Errorf("expected title %q, got %q", plan.Title, got.Title)
	}
	if len(got.Tasks) != 2 {
		t.Errorf("expected 2 tasks, got %d", len(got.Tasks))
	}

	plan2 := &types.Plan{
		SessionID:     session.ID,
		Author:        "master",
		ParentVersion: &plan.Version,
		Title:         "Updated Plan",
		Tasks: []types.Task{
			{ID: "task-1", Description: "First task", Status: types.TaskStatusDone},
			{ID: "task-2", Description: "Second task", Status: types.TaskStatusInProgress},
		},
		ChangeSummary: "Completed first task",
	}

	if err := db.CreatePlan(plan2); err != nil {
		t.Fatalf("CreatePlan v2 failed: %v", err)
	}

	if plan2.Version != 2 {
		t.Errorf("expected version 2, got %d", plan2.Version)
	}

	latest, _ := db.GetLatestPlan(session.ID)
	if latest.Version != 2 {
		t.Errorf("expected latest version 2, got %d", latest.Version)
	}

	v1, err := db.GetPlanByVersion(session.ID, 1)
	if err != nil {
		t.Fatalf("GetPlanByVersion failed: %v", err)
	}
	if v1.Title != "Test Plan" {
		t.Errorf("expected v1 title %q, got %q", "Test Plan", v1.Title)
	}

	versions, err := db.ListPlanVersions(session.ID)
	if err != nil {
		t.Fatalf("ListPlanVersions failed: %v", err)
	}
	if len(versions) != 2 {
		t.Errorf("expected 2 versions, got %d", len(versions))
	}

	latestVersion, err := db.GetLatestPlanVersion(session.ID)
	if err != nil {
		t.Fatalf("GetLatestPlanVersion failed: %v", err)
	}
	if latestVersion != 2 {
		t.Errorf("expected latest version 2, got %d", latestVersion)
	}
}
