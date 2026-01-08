package cli

import (
	"fmt"
	"os"

	"github.com/Joe-Degs/swarm/internal/config"
	"github.com/Joe-Degs/swarm/internal/db"
	"github.com/Joe-Degs/swarm/internal/tmux"
	"github.com/spf13/cobra"
)

var (
	cfg      *config.Config
	database *db.DB
	tmuxMgr  *tmux.Manager
)

var rootCmd = &cobra.Command{
	Use:   "swarm",
	Short: "Multi-agent orchestrator for Claude Code",
	Long: `Swarm coordinates multiple Claude Code agents running in parallel
within a tmux session, communicating through an append-only SQLite log.`,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		if cmd.Name() == "version" || cmd.Name() == "help" {
			return nil
		}

		var err error
		cfg, err = config.Load()
		if err != nil {
			return fmt.Errorf("load config: %w", err)
		}

		if err := cfg.EnsureDataDir(); err != nil {
			return fmt.Errorf("ensure data dir: %w", err)
		}

		database, err = db.New(cfg.DBPath())
		if err != nil {
			return fmt.Errorf("open database: %w", err)
		}

		tmuxMgr, err = tmux.New()
		if err != nil {
			return fmt.Errorf("init tmux: %w", err)
		}

		return nil
	},
	PersistentPostRun: func(cmd *cobra.Command, args []string) {
		if database != nil {
			database.Close()
		}
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.AddCommand(initCmd)
	rootCmd.AddCommand(listCmd)
	rootCmd.AddCommand(statusCmd)
	rootCmd.AddCommand(destroyCmd)
	rootCmd.AddCommand(resumeCmd)
	rootCmd.AddCommand(versionCmd)

	rootCmd.AddCommand(spawnCmd)
	rootCmd.AddCommand(agentsCmd)
	rootCmd.AddCommand(stopCmd)
	rootCmd.AddCommand(startCmd)
	rootCmd.AddCommand(attachCmd)
	rootCmd.AddCommand(worktreeCmd)
	rootCmd.AddCommand(checkCmd)

	rootCmd.AddCommand(logCmd)
	rootCmd.AddCommand(queryCmd)
	rootCmd.AddCommand(sendCmd)
	rootCmd.AddCommand(logsCmd)
	rootCmd.AddCommand(captureCmd)
}

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print version information",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("swarm v0.1.0")
	},
}
