// Package filestore persists metric snapshots to a JSON file.
package filestore

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"github.com/gshteynardt/metrics/internal/model"
)

// toMetrics converts metric maps to a slice sorted by type and ID.
func toMetrics(gauges map[string]float64, counters map[string]int64) []model.Metrics {
	m := make([]model.Metrics, 0, len(gauges)+len(counters))

	for id, value := range gauges {
		m = append(m, model.Metrics{ID: id, MType: model.Gauge, Value: &value})
	}

	for id, value := range counters {
		m = append(m, model.Metrics{ID: id, MType: model.Counter, Delta: &value})
	}

	slices.SortFunc(m, func(a, b model.Metrics) int {
		if c := cmp.Compare(a.MType, b.MType); c != 0 {
			return c
		}

		return cmp.Compare(a.ID, b.ID)
	})

	return m
}

// fromMetrics converts metrics to maps, rejecting entries that cannot be stored.
func fromMetrics(metrics []model.Metrics) (map[string]float64, map[string]int64, error) {
	g := make(map[string]float64)
	c := make(map[string]int64)

	for _, m := range metrics {
		switch m.MType {
		case model.Gauge:
			if m.Value == nil {
				return nil, nil, fmt.Errorf("metric (%q): gauge without value", m.ID)
			}

			g[m.ID] = *m.Value
		case model.Counter:
			if m.Delta == nil {
				return nil, nil, fmt.Errorf("metric (%q): counter without value", m.ID)
			}

			c[m.ID] = *m.Delta
		default:
			return nil, nil, fmt.Errorf("metric (%q): unknown type %q", m.ID, m.MType)
		}
	}

	return g, c, nil
}

// encode writes metrics to w as a JSON array.
func encode(w io.Writer, gauges map[string]float64, counters map[string]int64) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")

	if err := enc.Encode(toMetrics(gauges, counters)); err != nil {
		return fmt.Errorf("encode metrics: %w", err)
	}

	return nil
}

// decode reads a JSON array of metrics from r.
func decode(r io.Reader) (map[string]float64, map[string]int64, error) {
	var metrics []model.Metrics

	if err := json.NewDecoder(r).Decode(&metrics); err != nil {
		return nil, nil, fmt.Errorf("decode metrics: %w", err)
	}

	return fromMetrics(metrics)
}

// Store saves and loads metric snapshots at a fixed path.
type Store struct {
	path string
}

// New returns a Store that keeps snapshots at path.
func New(path string) *Store {
	return &Store{path: path}
}

// Save atomically replaces the file with the given metrics.
func (s *Store) Save(gauges map[string]float64, counters map[string]int64) (err error) {
	tmp, err := os.CreateTemp(filepath.Dir(s.path), filepath.Base(s.path)+".tmp-*")
	if err != nil {
		return fmt.Errorf("create temp file: %w", err)
	}

	defer func() {
		if err != nil {
			_ = tmp.Close()
			_ = os.Remove(tmp.Name())
		}
	}()

	if err = encode(tmp, gauges, counters); err != nil {
		return err
	}

	if err = tmp.Sync(); err != nil {
		return fmt.Errorf("sync temp file: %w", err)
	}

	if err = tmp.Close(); err != nil {
		return fmt.Errorf("close temp file: %w", err)
	}

	if err = os.Rename(tmp.Name(), s.path); err != nil {
		return fmt.Errorf("replace snapshot: %w", err)
	}

	return nil
}

// Load reads metrics from the file. A missing file yields no metrics and no error.
func (s *Store) Load() (map[string]float64, map[string]int64, error) {
	f, err := os.Open(s.path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, fmt.Errorf("open snapshot: %w", err)
	}
	defer f.Close()

	gauges, counters, err := decode(f)
	if err != nil {
		return nil, nil, fmt.Errorf("read %s: %w", s.path, err)
	}

	return gauges, counters, nil
}
