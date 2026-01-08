package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()

	if cfg.DefaultModel != "sonnet" {
		t.Errorf("expected default model sonnet, got %q", cfg.DefaultModel)
	}

	if cfg.Autonomy != "balanced" {
		t.Errorf("expected autonomy balanced, got %q", cfg.Autonomy)
	}

	if !cfg.UseWorktrees {
		t.Error("expected use_worktrees to be true by default")
	}

	if cfg.DataDir == "" {
		t.Error("expected data dir to be set")
	}
}

func TestLoad(t *testing.T) {
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() failed: %v", err)
	}

	if cfg == nil {
		t.Fatal("expected config, got nil")
	}

	if cfg.DefaultModel == "" {
		t.Error("expected default model to be set")
	}
}

func TestDBPath(t *testing.T) {
	cfg := DefaultConfig()
	dbPath := cfg.DBPath()

	if !filepath.IsAbs(dbPath) {
		t.Errorf("expected absolute path, got %q", dbPath)
	}

	if filepath.Base(dbPath) != "swarm.db" {
		t.Errorf("expected swarm.db, got %q", filepath.Base(dbPath))
	}
}

func TestEnsureDataDir(t *testing.T) {
	tmpDir := t.TempDir()
	cfg := &Config{
		DataDir: filepath.Join(tmpDir, "subdir", "swarm"),
	}

	if err := cfg.EnsureDataDir(); err != nil {
		t.Fatalf("EnsureDataDir failed: %v", err)
	}

	if _, err := os.Stat(cfg.DataDir); os.IsNotExist(err) {
		t.Error("expected data directory to be created")
	}
}
