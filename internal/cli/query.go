package cli

import (
	"fmt"
	"time"

	"github.com/Joe-Degs/swarm/internal/db"
	"github.com/Joe-Degs/swarm/internal/types"
	"github.com/spf13/cobra"
)

var queryCmd = &cobra.Command{
	Use:   "query",
	Short: "Query messages from the session log",
	Long: `Query messages from the session log with optional filters.

Session is determined by --session flag or SWARM_AGENT_ID environment variable.`,
	RunE: runQuery,
}

var (
	querySession string
	queryAgent   string
	queryType    string
	querySince   string
	queryLimit   int
)

func init() {
	queryCmd.Flags().StringVarP(&querySession, "session", "s", "", "Session name")
	queryCmd.Flags().StringVarP(&queryAgent, "agent", "a", "", "Filter by agent alias or ID")
	queryCmd.Flags().StringVarP(&queryType, "type", "t", "", "Filter by message type")
	queryCmd.Flags().StringVar(&querySince, "since", "", "Filter messages since duration (e.g., 1h, 30m, 2d)")
	queryCmd.Flags().IntVarP(&queryLimit, "limit", "n", 50, "Maximum number of messages to return")
}

func runQuery(cmd *cobra.Command, args []string) error {
	session, _, err := resolveSessionContext(querySession)
	if err != nil {
		return err
	}

	filter := db.MessageFilter{
		SessionID: session.ID,
		Limit:     queryLimit,
	}

	if queryAgent != "" {
		agent, err := resolveAgent(queryAgent, session.ID)
		if err != nil {
			return fmt.Errorf("resolve agent: %w", err)
		}
		filter.AgentID = agent.ID
	}

	if queryType != "" {
		msgType := types.MessageType(queryType)
		if !isValidMessageType(msgType) {
			return fmt.Errorf("invalid message type %q", queryType)
		}
		filter.Type = msgType
	}

	if querySince != "" {
		duration, err := parseDuration(querySince)
		if err != nil {
			return err
		}
		filter.Since = time.Now().Add(-duration)
	}

	messages, err := database.QueryMessages(filter)
	if err != nil {
		return fmt.Errorf("query messages: %w", err)
	}

	if len(messages) == 0 {
		fmt.Println("No messages found.")
		return nil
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
	}

	return nil
}

