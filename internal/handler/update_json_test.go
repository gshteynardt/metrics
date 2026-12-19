package handler

import (
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestUpdateMetricJSON(t *testing.T) {
	tests := []struct {
		name         string
		store        *fakeStore
		body         string
		wantStatus   int
		wantBody     string
		wantGauges   map[string]float64
		wantCounters map[string]int64
	}{
		{
			name:       "gauge is stored and echoed",
			store:      &fakeStore{},
			body:       `{"id":"Alloc","type":"gauge","value":1.5}`,
			wantStatus: http.StatusOK,
			wantBody:   `{"id":"Alloc","type":"gauge","value":1.5}`,
			wantGauges: map[string]float64{"Alloc": 1.5},
		},
		{
			name:         "counter responds with accumulated value",
			store:        &fakeStore{counters: map[string]int64{"PollCount": 5}},
			body:         `{"id":"PollCount","type":"counter","delta":3}`,
			wantStatus:   http.StatusOK,
			wantBody:     `{"id":"PollCount","type":"counter","delta":8}`,
			wantCounters: map[string]int64{"PollCount": 8},
		},
		{
			name:         "counter drops stray value from response",
			store:        &fakeStore{},
			body:         `{"id":"PollCount","type":"counter","delta":1,"value":2.5}`,
			wantStatus:   http.StatusOK,
			wantBody:     `{"id":"PollCount","type":"counter","delta":1}`,
			wantCounters: map[string]int64{"PollCount": 1},
		},
		{
			name:       "counter without delta",
			store:      &fakeStore{},
			body:       `{"id":"PollCount","type":"counter"}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "gauge without value",
			store:      &fakeStore{},
			body:       `{"id":"Alloc","type":"gauge"}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "unknown metric type",
			store:      &fakeStore{},
			body:       `{"id":"Alloc","type":"unknown","value":1}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "invalid JSON",
			store:      &fakeStore{},
			body:       `{"id":`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "gauge store error",
			store:      &fakeStore{err: errors.New("disk full")},
			body:       `{"id":"Alloc","type":"gauge","value":1.5}`,
			wantStatus: http.StatusInternalServerError,
		},
		{
			name:       "counter store error",
			store:      &fakeStore{err: errors.New("disk full")},
			body:       `{"id":"PollCount","type":"counter","delta":1}`,
			wantStatus: http.StatusInternalServerError,
		},
		{
			name:       "missing metric name",
			store:      &fakeStore{},
			body:       `{"type":"gauge","value":1}`,
			wantStatus: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serveJSON(t, tt.store, "/update", tt.body)

			assert.Equal(t, tt.wantStatus, rec.Code)
			assert.Equal(t, tt.wantGauges, tt.store.gauges)
			assert.Equal(t, tt.wantCounters, tt.store.counters)

			if tt.wantBody != "" {
				assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
				assert.JSONEq(t, tt.wantBody, rec.Body.String())
			}
		})
	}
}
