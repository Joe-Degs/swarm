package cli

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"time"

	"github.com/Joe-Degs/swarm/internal/types"
)

func resolveSessionContext(sessionFlag string) (*types.Session, *types.Agent, error) {
	if sessionFlag != "" {
		session, err := database.GetSessionByName(sessionFlag)
		if err != nil {
			return nil, nil, fmt.Errorf("get session: %w", err)
		}
		if session == nil {
			return nil, nil, fmt.Errorf("session %q not found", sessionFlag)
		}
		return session, nil, nil
	}

	agentID := os.Getenv("SWARM_AGENT_ID")
	if agentID == "" {
		return nil, nil, fmt.Errorf("no session specified (use --session or run from agent pane with SWARM_AGENT_ID)")
	}

	agent, err := database.GetAgent(agentID)
	if err != nil {
		return nil, nil, fmt.Errorf("get agent: %w", err)
	}
	if agent == nil {
		return nil, nil, fmt.Errorf("agent %q not found", agentID)
	}

	session, err := database.GetSession(agent.SessionID)
	if err != nil {
		return nil, nil, fmt.Errorf("get session: %w", err)
	}
	if session == nil {
		return nil, nil, fmt.Errorf("session for agent %q not found", agentID)
	}

	return session, agent, nil
}

var durationRegex = regexp.MustCompile(`^(\d+)(s|m|h|d)$`)

func parseDuration(s string) (time.Duration, error) {
	if s == "" {
		return 0, nil
	}

	matches := durationRegex.FindStringSubmatch(s)
	if matches == nil {
		return 0, fmt.Errorf("invalid duration format %q (use: 30s, 5m, 2h, 1d)", s)
	}

	value, _ := strconv.Atoi(matches[1])
	unit := matches[2]

	switch unit {
	case "s":
		return time.Duration(value) * time.Second, nil
	case "m":
		return time.Duration(value) * time.Minute, nil
	case "h":
		return time.Duration(value) * time.Hour, nil
	case "d":
		return time.Duration(value) * 24 * time.Hour, nil
	default:
		return 0, fmt.Errorf("unknown duration unit %q", unit)
	}
}

func truncate(s string, maxLen int) string {
	if maxLen < 4 || len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}

func getAgentAlias(agentID string) string {
	if agentID == "human" || agentID == "system" {
		return agentID
	}
	agent, err := database.GetAgent(agentID)
	if err != nil || agent == nil {
		if len(agentID) > 8 {
			return agentID[:8]
		}
		return agentID
	}
	return agent.Alias
}

func isValidMessageType(t types.MessageType) bool {
	switch t {
	case types.MessageTypeCheckpoint,
		types.MessageTypeQuery,
		types.MessageTypeResponse,
		types.MessageTypeDirective,
		types.MessageTypeHuman,
		types.MessageTypeSystem,
		types.MessageTypeTaskStarted,
		types.MessageTypeTaskComplete,
		types.MessageTypeTaskVerified,
		types.MessageTypeTaskBlocked,
		types.MessageTypeTaskAssigned,
		types.MessageTypePlanUpdated,
		types.MessageTypeToolUse:
		return true
	default:
		return false
	}
}
