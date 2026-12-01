package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseServer(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		want    Server
		wantErr bool
	}{
		{
			name: "default address",
			args: nil,
			want: Server{Addr: "localhost:8080"},
		},
		{
			name: "custom address",
			args: []string{"-a=localhost:9090"},
			want: Server{Addr: "localhost:9090"},
		},
		{
			name: "all interfaces",
			args: []string{"-a=:8080"},
			want: Server{Addr: ":8080"},
		},
		{
			name:    "unknown flag",
			args:    []string{"-x=1"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseServer(tt.args)

			if tt.wantErr {
				require.Error(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}
