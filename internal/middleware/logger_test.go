package middleware

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type logEntry struct {
	Method   string `json:"method"`
	URI      string `json:"uri"`
	Status   int    `json:"status"`
	Size     int    `json:"size"`
	Duration *int64 `json:"duration"`
}

func TestLogger(t *testing.T) {
	tests := []struct {
		name       string
		handler    http.HandlerFunc
		wantStatus int
		wantSize   int
	}{
		{
			name:       "implicit 200 with body",
			handler:    func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("ok")) },
			wantStatus: http.StatusOK,
			wantSize:   2,
		},
		{
			name:       "explicit status",
			handler:    func(w http.ResponseWriter, _ *http.Request) { http.Error(w, "not found", http.StatusNotFound) },
			wantStatus: http.StatusNotFound,
			wantSize:   len("not found\n"),
		},
		{
			name:       "empty response",
			handler:    func(http.ResponseWriter, *http.Request) {},
			wantStatus: http.StatusOK,
			wantSize:   0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			logger := slog.New(slog.NewJSONHandler(&buf, nil))

			req := httptest.NewRequest(http.MethodPost, "/update/counter/x/5?a=1", nil)
			rec := httptest.NewRecorder()

			Logger(logger)(tt.handler).ServeHTTP(rec, req)

			var got logEntry
			require.NoError(t, json.Unmarshal(buf.Bytes(), &got))

			assert.Equal(t, http.MethodPost, got.Method)
			assert.Equal(t, "/update/counter/x/5?a=1", got.URI)
			assert.Equal(t, tt.wantStatus, got.Status)
			assert.Equal(t, tt.wantSize, got.Size)
			assert.NotNil(t, got.Duration)
		})
	}
}
