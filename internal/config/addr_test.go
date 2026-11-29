package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValidateServerAddr(t *testing.T) {
	tests := []struct {
		addr    string
		wantErr bool
	}{
		{addr: "localhost:8080"},
		{addr: "[::1]:8080"},
		{addr: "http://localhost:8080", wantErr: true},
		{addr: "localhost", wantErr: true},
		{addr: ":8080", wantErr: true},
		{addr: "localhost:abc", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.addr, func(t *testing.T) {
			err := validateServerAddr(tt.addr)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
