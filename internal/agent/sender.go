package agent

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/gshteynardt/metrics/internal/model"
)

type metricsSource interface {
	Snapshot() (map[string]float64, int64)
	AckPollCount(n int64)
}

// SenderConfig holds the parameters a Sender needs.
type SenderConfig struct {
	ServerURL string
}

// Sender reports stored metrics to the server over HTTP.
type Sender struct {
	storage   metricsSource
	serverURL string
	client    *http.Client
}

// NewSender returns a Sender that reads metrics from storage
// and sends them to the server at cfg.ServerURL.
func NewSender(storage metricsSource, cfg SenderConfig) *Sender {
	return &Sender{
		storage:   storage,
		serverURL: cfg.ServerURL,
		client:    &http.Client{Timeout: 5 * time.Second},
	}
}

// sendOne posts a single metric as JSON to /update.
// Any error it returns names the metric that failed.
func (s *Sender) sendOne(m model.Metrics) (err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("send %s %s: %w", m.MType, m.ID, err)
		}
	}()

	body, err := json.Marshal(m)
	if err != nil {
		return fmt.Errorf("marshal: %w", err)
	}

	compressed, err := compress(body)
	if err != nil {
		return fmt.Errorf("compress: %w", err)
	}

	req, err := http.NewRequest(http.MethodPost, s.serverURL+"/update", bytes.NewReader(compressed))
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Content-Encoding", "gzip")
	resp, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("do request: %w", err)
	}

	defer func() {
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status %d", resp.StatusCode)
	}

	return nil
}

// Send posts every stored gauge and the PollCount counter to the server.
// It stops at the first failed request and returns its error.
// On success it acknowledges the sent PollCount in storage.
func (s *Sender) Send() error {
	gauges, pollCount := s.storage.Snapshot()

	for name, value := range gauges {
		if err := s.sendOne(model.Metrics{ID: name, MType: model.Gauge, Value: &value}); err != nil {
			return err
		}
	}

	if err := s.sendOne(model.Metrics{ID: "PollCount", MType: model.Counter, Delta: &pollCount}); err != nil {
		return err
	}

	s.storage.AckPollCount(pollCount)
	return nil
}
