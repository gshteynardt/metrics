package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func serve(t *testing.T, store MetricStorage, method, target string) *httptest.ResponseRecorder {
	t.Helper()

	rec := httptest.NewRecorder()
	Routes(store).ServeHTTP(rec, httptest.NewRequest(method, target, nil))

	return rec
}

func serveJSON(t *testing.T, store MetricStorage, target, body string) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequest(http.MethodPost, target, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()
	Routes(store).ServeHTTP(rec, req)

	return rec
}
