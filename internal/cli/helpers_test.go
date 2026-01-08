package cli

import (
	"testing"
	"time"

	"github.com/Joe-Degs/swarm/internal/types"
)

func TestParseDuration(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    time.Duration
		wantErr bool
	}{
		{
			name:  "empty string",
			input: "",
			want:  0,
		},
		{
			name:  "seconds",
			input: "30s",
			want:  30 * time.Second,
		},
		{
			name:  "minutes",
			input: "5m",
			want:  5 * time.Minute,
		},
		{
			name:  "hours",
			input: "2h",
			want:  2 * time.Hour,
		},
		{
			name:  "days",
			input: "1d",
			want:  24 * time.Hour,
		},
		{
			name:  "large number",
			input: "100m",
			want:  100 * time.Minute,
		},
		{
			name:    "invalid format no unit",
			input:   "30",
			wantErr: true,
		},
		{
			name:    "invalid format bad unit",
			input:   "30x",
			wantErr: true,
		},
		{
			name:    "invalid format letters",
			input:   "abc",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseDuration(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Errorf("parseDuration(%q) expected error, got nil", tt.input)
				}
				return
			}
			if err != nil {
				t.Errorf("parseDuration(%q) unexpected error: %v", tt.input, err)
				return
			}
			if got != tt.want {
				t.Errorf("parseDuration(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestTruncate(t *testing.T) {
	tests := []struct {
		name   string
		input  string
		maxLen int
		want   string
	}{
		{
			name:   "short string unchanged",
			input:  "hello",
			maxLen: 10,
			want:   "hello",
		},
		{
			name:   "exact length unchanged",
			input:  "hello",
			maxLen: 5,
			want:   "hello",
		},
		{
			name:   "long string truncated",
			input:  "hello world this is a long string",
			maxLen: 15,
			want:   "hello world ...",
		},
		{
			name:   "maxLen too small returns original",
			input:  "hello",
			maxLen: 3,
			want:   "hello",
		},
		{
			name:   "maxLen exactly 4",
			input:  "hello",
			maxLen: 4,
			want:   "h...",
		},
		{
			name:   "empty string",
			input:  "",
			maxLen: 10,
			want:   "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := truncate(tt.input, tt.maxLen)
			if got != tt.want {
				t.Errorf("truncate(%q, %d) = %q, want %q", tt.input, tt.maxLen, got, tt.want)
			}
		})
	}
}

func TestIsValidMessageType(t *testing.T) {
	validTypes := []types.MessageType{
		types.MessageTypeCheckpoint,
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
		types.MessageTypeToolUse,
	}

	for _, mt := range validTypes {
		t.Run(string(mt), func(t *testing.T) {
			if !isValidMessageType(mt) {
				t.Errorf("isValidMessageType(%q) = false, want true", mt)
			}
		})
	}

	invalidTypes := []types.MessageType{
		"invalid",
		"",
		"CHECKPOINT",
		"unknown_type",
	}

	for _, mt := range invalidTypes {
		t.Run("invalid_"+string(mt), func(t *testing.T) {
			if isValidMessageType(mt) {
				t.Errorf("isValidMessageType(%q) = true, want false", mt)
			}
		})
	}
}
