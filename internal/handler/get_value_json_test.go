package handler

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetValueJSON(t *testing.T) {
	store := &fakeStore{
		gauges:   map[string]float64{"Alloc": 1.5},
		counters: map[string]int64{"PollCount": 5},
	}

	tests := []struct {
		name       string
		body       string
		wantStatus int
		wantBody   string
	}{
		{
			name:       "gauge",
			body:       `{"id":"Alloc","type":"gauge"}`,
			wantStatus: http.StatusOK,
			wantBody:   `{"id":"Alloc","type":"gauge","value":1.5}`,
		},
		{
			name:       "counter ignores stray value from request",
			body:       `{"id":"PollCount","type":"counter","value":9.9}`,
			wantStatus: http.StatusOK,
			wantBody:   `{"id":"PollCount","type":"counter","delta":5}`,
		},
		{
			name:       "metric not found",
			body:       `{"id":"Missing","type":"gauge"}`,
			wantStatus: http.StatusNotFound,
		},
		{
			name:       "unknown metric type",
			body:       `{"id":"Alloc","type":"unknown"}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "invalid JSON",
			body:       `{"id":`,
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serveJSON(t, store, "/value", tt.body)

			assert.Equal(t, tt.wantStatus, rec.Code)

			if tt.wantBody != "" {
				assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
				assert.JSONEq(t, tt.wantBody, rec.Body.String())
			}
		})
	}
}
