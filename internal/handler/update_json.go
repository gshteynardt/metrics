package handler

import (
	"encoding/json"
	"net/http"

	"github.com/gshteynardt/metrics/internal/model"
)

// UpdateMetricJSON returns a handler for POST /update that accepts a metric
// as JSON, stores it and responds with the metric's current value.
func UpdateMetricJSON(w MetricWriter) http.HandlerFunc {
	return func(rw http.ResponseWriter, r *http.Request) {
		var m model.Metrics
		if err := json.NewDecoder(r.Body).Decode(&m); err != nil {
			http.Error(rw, "invalid JSON", http.StatusBadRequest)
			return
		}

		if m.ID == "" {
			http.Error(rw, "metric name is required", http.StatusNotFound)
			return
		}

		switch m.MType {
		case model.Counter:
			if m.Delta == nil {
				http.Error(rw, "invalid counter value", http.StatusBadRequest)
				return
			}

			total, err := w.UpdateCounter(m.ID, *m.Delta)
			if err != nil {
				writeStoreError(rw)
				return
			}

			m.Delta, m.Value = &total, nil

		case model.Gauge:
			if m.Value == nil {
				http.Error(rw, "invalid gauge value", http.StatusBadRequest)
				return
			}

			if err := w.UpdateGauge(m.ID, *m.Value); err != nil {
				writeStoreError(rw)
				return
			}

			m.Delta = nil

		default:
			http.Error(rw, "unknown metric type", http.StatusBadRequest)
			return
		}

		rw.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(rw).Encode(m)
	}
}
