package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type Config struct {
	DataDir      string `json:"data_dir"`
	DefaultModel string `json:"default_model"`
	Autonomy     string `json:"autonomy"`
	UseWorktrees bool   `json:"use_worktrees"`
}

func DefaultConfig() *Config {
	homeDir, _ := os.UserHomeDir()
	return &Config{
		DataDir:      filepath.Join(homeDir, ".claude", "swarm"),
		DefaultModel: "sonnet",
		Autonomy:     "balanced",
		UseWorktrees: true,
	}
}

func Load() (*Config, error) {
	cfg := DefaultConfig()

	homeDir, err := os.UserHomeDir()
	if err != nil {
		return cfg, nil
	}

	settingsPath := filepath.Join(homeDir, ".claude", "settings.json")
	data, err := os.ReadFile(settingsPath)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil
		}
		return nil, fmt.Errorf("read settings: %w", err)
	}

	var settings map[string]json.RawMessage
	if err := json.Unmarshal(data, &settings); err != nil {
		return cfg, nil
	}

	swarmData, ok := settings["swarm"]
	if !ok {
		return cfg, nil
	}

	if err := json.Unmarshal(swarmData, cfg); err != nil {
		return nil, fmt.Errorf("parse swarm config: %w", err)
	}

	if cfg.DataDir == "" {
		cfg.DataDir = filepath.Join(homeDir, ".claude", "swarm")
	}
	if cfg.DefaultModel == "" {
		cfg.DefaultModel = "sonnet"
	}
	if cfg.Autonomy == "" {
		cfg.Autonomy = "balanced"
	}

	return cfg, nil
}

func (c *Config) DBPath() string {
	return filepath.Join(c.DataDir, "swarm.db")
}

func (c *Config) EnsureDataDir() error {
	return os.MkdirAll(c.DataDir, 0755)
}

func (c *Config) SessionDir(sessionID string) string {
	return filepath.Join(c.DataDir, "sessions", sessionID)
}

func (c *Config) MasterContextPath(sessionID string) string {
	return filepath.Join(c.SessionDir(sessionID), "master.claude.md")
}

func (c *Config) WorkerContextPath(sessionID, agentID string) string {
	return filepath.Join(c.SessionDir(sessionID), "workers", agentID+".claude.md")
}

func (c *Config) EnsureSessionDir(sessionID string) error {
	workersDir := filepath.Join(c.SessionDir(sessionID), "workers")
	return os.MkdirAll(workersDir, 0755)
}
