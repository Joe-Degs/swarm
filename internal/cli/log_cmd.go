package cli

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/Joe-Degs/swarm/internal/types"
	"github.com/spf13/cobra"
)

var logCmd = &cobra.Command{
	Use:   "log <message>",
	Short: "Append a message to the session log",
	Long: `Append a message to the session log for the current session.

Session is determined by --session flag or SWARM_AGENT_ID environment variable.
The agent ID is automatically set from SWARM_AGENT_ID if available.`,
	Args: cobra.MaximumNArgs(1),
	RunE: runLog,
}

var (
	logSession string
	logType    string
	logStdin   bool
)

func init() {
	logCmd.Flags().StringVarP(&logSession, "session", "s", "", "Session name")
	logCmd.Flags().StringVarP(&logType, "type", "t", "checkpoint", "Message type (checkpoint, query, directive, human, system, task_started, task_complete, task_blocked, tool_use)")
	logCmd.Flags().BoolVar(&logStdin, "stdin", false, "Read message from stdin")
}

func runLog(cmd *cobra.Command, args []string) error {
	session, agent, err := resolveSessionContext(logSession)
	if err != nil {
		return err
	}

	var content string
	if logStdin {
		data, err := io.ReadAll(os.Stdin)
		if err != nil {
			return fmt.Errorf("read stdin: %w", err)
		}
		content = strings.TrimSpace(string(data))
	} else if len(args) > 0 {
		content = args[0]
	} else {
		return fmt.Errorf("message required (provide as argument or use --stdin)")
	}

	if content == "" {
		return fmt.Errorf("message cannot be empty")
	}

	agentID := ""
	if agent != nil {
		agentID = agent.ID
	} else {
		agentID = os.Getenv("SWARM_AGENT_ID")
		if agentID == "" {
			agentID = "human"
		}
	}

	msgType := types.MessageType(logType)
	if !isValidMessageType(msgType) {
		return fmt.Errorf("invalid message type %q", logType)
	}

	msg := &types.Message{
		SessionID: session.ID,
		AgentID:   agentID,
		Type:      msgType,
		Content:   content,
	}

	if err := database.InsertMessage(msg); err != nil {
		return fmt.Errorf("insert message: %w", err)
	}

	fmt.Printf("Logged: [%s] %s\n", msgType, truncate(content, 60))
	return nil
}

