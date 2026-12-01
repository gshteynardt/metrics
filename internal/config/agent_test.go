package config

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseAgent(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		want    Agent
		wantErr bool
	}{
		{
			name: "defaults",
			args: nil,
			want: Agent{Sender: AgentSender{ServerURL: "http://localhost:8080"}, Intervals: AgentIntervals{Report: 10 * time.Second, Poll: 2 * time.Second}},
		},
		{
			name: "custom values",
			args: []string{"-a=localhost:9090", "-r=5", "-p=1"},
			want: Agent{Sender: AgentSender{ServerURL: "http://localhost:9090"}, Intervals: AgentIntervals{Report: 5 * time.Second, Poll: time.Second}},
		},
		{
			name:    "unknown flag",
			args:    []string{"-x=1"},
			wantErr: true,
		},
		{
			name:    "address with scheme",
			args:    []string{"-a=http://localhost:8080"},
			wantErr: true,
		},
		{
			name:    "non-positive poll interval",
			args:    []string{"-p=0"},
			wantErr: true,
		},
		{
			name:    "non-positive report interval",
			args:    []string{"-r=-1"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseAgent(tt.args)

			if tt.wantErr {
				require.Error(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}
