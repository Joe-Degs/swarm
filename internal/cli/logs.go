package cli

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"text/tabwriter"
	"time"

	"github.com/Joe-Degs/swarm/internal/db"
	"github.com/Joe-Degs/swarm/internal/types"
	"github.com/spf13/cobra"
)

var logsCmd = &cobra.Command{
	Use:   "logs",
	Short: "View and follow session logs",
	Long: `View session logs with filtering, formatting, and follow mode.

This is the admin-facing command for log inspection.
Use --follow to stream new messages in real-time.
Use --export to output in JSON or CSV format.`,
	RunE: runLogs,
}

var (
	logsSession  string
	logsAgent    string
	logsTail     int
	logsFollow   bool
	logsInterval int
	logsExport   string
	logsSince    string
)

func init() {
	logsCmd.Flags().StringVarP(&logsSession, "session", "s", "", "Session name")
	logsCmd.Flags().StringVarP(&logsAgent, "agent", "a", "", "Filter by agent alias or ID")
	logsCmd.Flags().IntVar(&logsTail, "tail", 50, "Number of recent messages to show")
	logsCmd.Flags().BoolVarP(&logsFollow, "follow", "f", false, "Follow mode (stream new messages)")
	logsCmd.Flags().IntVar(&logsInterval, "interval", 2, "Polling interval in seconds for follow mode")
	logsCmd.Flags().StringVar(&logsExport, "export", "", "Export format (json, csv)")
	logsCmd.Flags().StringVar(&logsSince, "since", "", "Show messages since duration (e.g., 1h, 30m)")
}

func runLogs(cmd *cobra.Command, args []string) error {
	session, _, err := resolveSessionContext(logsSession)
	if err != nil {
		return err
	}

	filter := db.MessageFilter{
		SessionID: session.ID,
		Limit:     logsTail,
	}

	if logsAgent != "" {
		agent, err := resolveAgent(logsAgent, session.ID)
		if err != nil {
			return fmt.Errorf("resolve agent: %w", err)
		}
		filter.AgentID = agent.ID
	}

	if logsSince != "" {
		duration, err := parseDuration(logsSince)
		if err != nil {
			return err
		}
		filter.Since = time.Now().Add(-duration)
	}

	messages, err := database.QueryMessages(filter)
	if err != nil {
		return fmt.Errorf("query messages: %w", err)
	}

	for i, j := 0, len(messages)-1; i < j; i, j = i+1, j-1 {
		messages[i], messages[j] = messages[j], messages[i]
	}

	switch logsExport {
	case "json":
		return exportJSON(messages)
	case "csv":
		return exportCSV(messages)
	case "":
		printMessages(messages)
	default:
		return fmt.Errorf("unknown export format %q (use: json, csv)", logsExport)
	}

	if logsFollow {
		return followLogs(filter, messages)
	}

	return nil
}

func printMessages(messages []*types.Message) {
	if len(messages) == 0 {
		fmt.Println("No messages found.")
		return
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	for _, msg := range messages {
		agentAlias := getAgentAlias(msg.AgentID)
		fmt.Fprintf(w, "[%s]\t%s\t(%s)\t%s\n",
			msg.Timestamp.Format("15:04:05"),
			agentAlias,
			msg.Type,
			msg.Content,
		)
	}
	w.Flush()
}

func exportJSON(messages []*types.Message) error {
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	return encoder.Encode(messages)
}

func exportCSV(messages []*types.Message) error {
	w := csv.NewWriter(os.Stdout)
	defer w.Flush()

	if err := w.Write([]string{"id", "timestamp", "session_id", "agent_id", "type", "content", "metadata"}); err != nil {
		return fmt.Errorf("write csv header: %w", err)
	}

	for _, msg := range messages {
		record := []string{
			fmt.Sprintf("%d", msg.ID),
			msg.Timestamp.Format(time.RFC3339),
			msg.SessionID,
			msg.AgentID,
			string(msg.Type),
			msg.Content,
			msg.Metadata,
		}
		if err := w.Write(record); err != nil {
			return fmt.Errorf("write csv record: %w", err)
		}
	}

	return nil
}

func followLogs(filter db.MessageFilter, initialMessages []*types.Message) error {
	lastTimestamp := time.Now()
	if len(initialMessages) > 0 {
		lastTimestamp = initialMessages[len(initialMessages)-1].Timestamp
	}

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	ticker := time.NewTicker(time.Duration(logsInterval) * time.Second)
	defer ticker.Stop()

	fmt.Fprintln(os.Stderr, "Following logs (Ctrl+C to stop)...")

	for {
		select {
		case <-sigChan:
			fmt.Fprintln(os.Stderr, "\nStopped following.")
			return nil
		case <-ticker.C:
			filter.Since = lastTimestamp.Add(time.Nanosecond)
			filter.Limit = 100

			messages, err := database.QueryMessages(filter)
			if err != nil {
				fmt.Fprintf(os.Stderr, "warning: query error: %v\n", err)
				continue
			}

			for i := len(messages) - 1; i >= 0; i-- {
				msg := messages[i]
				agentAlias := getAgentAlias(msg.AgentID)
				fmt.Printf("[%s] %s (%s): %s\n",
					msg.Timestamp.Format("15:04:05"),
					agentAlias,
					msg.Type,
					msg.Content,
				)
				if msg.Timestamp.After(lastTimestamp) {
					lastTimestamp = msg.Timestamp
				}
			}
		}
	}
}
