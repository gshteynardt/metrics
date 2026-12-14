package agent

import (
	"compress/gzip"
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gshteynardt/metrics/internal/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeStorage returns a fixed snapshot and records the acknowledged PollCount.
type fakeStorage struct {
	gauges    map[string]float64
	pollCount int64
	acked     int64
}

func (f *fakeStorage) Snapshot() (map[string]float64, int64) {
	return maps.Clone(f.gauges), f.pollCount
}

func (f *fakeStorage) AckPollCount(n int64) {
	f.acked = n
}

// newServer starts a test server that checks each request is a gzipped JSON
// POST /update, records the decoded metric and replies with status.
func newServer(t *testing.T, status int) (*httptest.Server, *[]model.Metrics) {
	t.Helper()

	var got []model.Metrics
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "/update", r.URL.Path)
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))
		assert.Equal(t, "gzip", r.Header.Get("Content-Encoding"))

		zr, err := gzip.NewReader(r.Body)
		if !assert.NoError(t, err) {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		defer zr.Close()

		var m model.Metrics
		assert.NoError(t, json.NewDecoder(zr).Decode(&m))
		got = append(got, m)

		w.WriteHeader(status)
	}))
	t.Cleanup(srv.Close)

	return srv, &got
}

func ptr[T any](v T) *T { return &v }

func TestSender_Send(t *testing.T) {
	srv, got := newServer(t, http.StatusOK)
	fake := &fakeStorage{gauges: map[string]float64{"Alloc": 1.5, "HeapAlloc": 3}, pollCount: 5}

	err := NewSender(fake, SenderConfig{ServerURL: srv.URL}).Send()

	require.NoError(t, err)
	assert.ElementsMatch(t, []model.Metrics{
		{ID: "Alloc", MType: model.Gauge, Value: ptr(1.5)},
		{ID: "HeapAlloc", MType: model.Gauge, Value: ptr(3.0)},
		{ID: "PollCount", MType: model.Counter, Delta: ptr(int64(5))},
	}, *got)
	assert.Equal(t, int64(5), fake.acked)
}

func TestSender_Send_ServerError(t *testing.T) {
	srv, got := newServer(t, http.StatusInternalServerError)
	fake := &fakeStorage{gauges: map[string]float64{"Alloc": 1.5}, pollCount: 3}

	err := NewSender(fake, SenderConfig{ServerURL: srv.URL}).Send()

	assert.ErrorContains(t, err, "500")
	assert.Len(t, *got, 1, "sending stops at the first failure")
	assert.Zero(t, fake.acked)
}

func TestSender_Send_ServerUnavailable(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	addr := srv.URL
	srv.Close()

	fake := &fakeStorage{gauges: map[string]float64{"Alloc": 1.5}, pollCount: 1}

	err := NewSender(fake, SenderConfig{ServerURL: addr}).Send()

	assert.Error(t, err)
	assert.Zero(t, fake.acked)
}
