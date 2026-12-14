package handler

import (
	"encoding/json"
	"net/http"

	"github.com/gshteynardt/metrics/internal/model"
)

// GetValueJSON returns a handler for POST /value that responds
// with the stored value of the metric named in the JSON body.
func GetValueJSON(mr MetricReader) http.HandlerFunc {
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

		res := model.Metrics{ID: m.ID, MType: m.MType}

		switch m.MType {
		case model.Counter:
			value, ok := mr.GetCounter(m.ID)
			if !ok {
				http.Error(rw, "metric not found", http.StatusNotFound)
				return
			}

			res.Delta = &value

		case model.Gauge:
			value, ok := mr.GetGauge(m.ID)
			if !ok {
				http.Error(rw, "metric not found", http.StatusNotFound)
				return
			}

			res.Value = &value

		default:
			http.Error(rw, "unknown metric type", http.StatusBadRequest)
			return
		}

		rw.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(rw).Encode(res)
	}
}
