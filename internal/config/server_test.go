package config

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseServer(t *testing.T) {
	defaultStorage := StorageConfig{
		Interval: 300 * time.Second,
		Path:     "metrics.json",
		Restore:  false,
	}

	tests := []struct {
		name    string
		args    []string
		environ map[string]string
		want    Server
		wantErr bool
	}{
		{
			name: "defaults",
			args: nil,
			want: Server{Addr: "localhost:8080", Storage: defaultStorage},
		},
		{
			name: "custom address",
			args: []string{"-a=localhost:9090"},
			want: Server{Addr: "localhost:9090", Storage: defaultStorage},
		},
		{
			name: "all interfaces",
			args: []string{"-a=:8080"},
			want: Server{Addr: ":8080", Storage: defaultStorage},
		},
		{
			name:    "env overrides address flag",
			args:    []string{"-a=localhost:9090"},
			environ: map[string]string{"ADDRESS": "localhost:9091"},
			want:    Server{Addr: "localhost:9091", Storage: defaultStorage},
		},
		{
			name: "custom storage flags",
			args: []string{"-i=10", "-f=/data/metrics.json", "-r"},
			want: Server{
				Addr: "localhost:8080",
				Storage: StorageConfig{
					Interval: 10 * time.Second,
					Path:     "/data/metrics.json",
					Restore:  true,
				},
			},
		},
		{
			name: "zero interval means synchronous save",
			args: []string{"-i=0"},
			want: Server{
				Addr: "localhost:8080",
				Storage: StorageConfig{
					Interval: 0,
					Path:     "metrics.json",
				},
			},
		},
		{
			name: "env overrides storage flags",
			args: []string{"-i=10", "-f=flag.json", "-r=false"},
			environ: map[string]string{
				"STORE_INTERVAL":    "20",
				"FILE_STORAGE_PATH": "env.json",
				"RESTORE":           "true",
			},
			want: Server{
				Addr: "localhost:8080",
				Storage: StorageConfig{
					Interval: 20 * time.Second,
					Path:     "env.json",
					Restore:  true,
				},
			},
		},
		{
			name:    "env false overrides restore flag",
			args:    []string{"-r"},
			environ: map[string]string{"RESTORE": "false"},
			want:    Server{Addr: "localhost:8080", Storage: defaultStorage},
		},
		{
			name: "empty path disables restore",
			args: []string{"-f=", "-r"},
			want: Server{
				Addr: "localhost:8080",
				Storage: StorageConfig{
					Interval: 300 * time.Second,
					Path:     "",
					Restore:  false,
				},
			},
		},
		{
			name:    "invalid address",
			args:    []string{"-a=http://localhost:8080"},
			wantErr: true,
		},
		{
			name:    "negative interval flag",
			args:    []string{"-i=-1"},
			wantErr: true,
		},
		{
			name:    "negative interval env",
			environ: map[string]string{"STORE_INTERVAL": "-1"},
			wantErr: true,
		},
		{
			name:    "non-numeric interval env",
			environ: map[string]string{"STORE_INTERVAL": "abc"},
			wantErr: true,
		},
		{
			name:    "invalid restore env",
			environ: map[string]string{"RESTORE": "abc"},
			wantErr: true,
		},
		{
			name:    "unknown flag",
			args:    []string{"-x=1"},
			wantErr: true,
		},
		{
			name:    "unexpected positional argument",
			args:    []string{"extra"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseServer(tt.args, tt.environ)

			if tt.wantErr {
				require.Error(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}
