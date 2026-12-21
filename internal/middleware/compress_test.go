package middleware

import (
	"bytes"
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func gzipBytes(t *testing.T, data []byte) []byte {
	t.Helper()

	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	_, err := zw.Write(data)
	require.NoError(t, err)
	require.NoError(t, zw.Close())

	return buf.Bytes()
}

func gunzipBytes(t *testing.T, data []byte) []byte {
	t.Helper()

	zr, err := gzip.NewReader(bytes.NewReader(data))
	require.NoError(t, err)

	out, err := io.ReadAll(zr)
	require.NoError(t, err)

	return out
}

func TestCompress(t *testing.T) {
	const body = `{"id":"x","type":"gauge","value":1.5}`

	respond := func(contentType string) http.HandlerFunc {
		return func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", contentType)
			_, _ = w.Write([]byte(body))
		}
	}

	tests := []struct {
		name           string
		acceptEncoding string
		handler        http.HandlerFunc
		wantStatus     int
		wantCompressed bool
		wantBody       string
	}{
		{
			name:           "json is compressed",
			acceptEncoding: "gzip",
			handler:        respond("application/json"),
			wantStatus:     http.StatusOK,
			wantCompressed: true,
			wantBody:       body,
		},
		{
			name:           "html with charset is compressed",
			acceptEncoding: "gzip",
			handler:        respond("text/html; charset=utf-8"),
			wantStatus:     http.StatusOK,
			wantCompressed: true,
			wantBody:       body,
		},
		{
			name:           "plain text is not compressed",
			acceptEncoding: "gzip",
			handler:        respond("text/plain; charset=utf-8"),
			wantStatus:     http.StatusOK,
			wantBody:       body,
		},
		{
			name:       "client without gzip support",
			handler:    respond("application/json"),
			wantStatus: http.StatusOK,
			wantBody:   body,
		},
		{
			name:           "gzip refused with q=0",
			acceptEncoding: "br, gzip;q=0",
			handler:        respond("application/json"),
			wantStatus:     http.StatusOK,
			wantBody:       body,
		},
		{
			name:           "explicit gzip;q=0 overrides wildcard",
			acceptEncoding: "*, gzip;q=0",
			handler:        respond("application/json"),
			wantStatus:     http.StatusOK,
			wantBody:       body,
		},
		{
			name:           "wildcard accepts gzip",
			acceptEncoding: "*",
			handler:        respond("application/json"),
			wantStatus:     http.StatusOK,
			wantCompressed: true,
			wantBody:       body,
		},
		{
			name:           "weighted gzip is compressed",
			acceptEncoding: "br;q=1.0, GZIP;q=0.5",
			handler:        respond("application/json"),
			wantStatus:     http.StatusOK,
			wantCompressed: true,
			wantBody:       body,
		},
		{
			name:           "error response keeps its status",
			acceptEncoding: "gzip",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				http.Error(w, "not found", http.StatusNotFound)
			},
			wantStatus: http.StatusNotFound,
			wantBody:   "not found\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			if tt.acceptEncoding != "" {
				req.Header.Set("Accept-Encoding", tt.acceptEncoding)
			}
			rec := httptest.NewRecorder()

			Compress(tt.handler).ServeHTTP(rec, req)

			assert.Equal(t, tt.wantStatus, rec.Code)

			got := rec.Body.Bytes()
			if tt.wantCompressed {
				assert.Equal(t, "gzip", rec.Header().Get("Content-Encoding"))
				got = gunzipBytes(t, got)
			} else {
				assert.Empty(t, rec.Header().Get("Content-Encoding"))
			}
			assert.Equal(t, tt.wantBody, string(got))
		})
	}
}

func TestDecompress(t *testing.T) {
	const body = `{"id":"x","type":"gauge","value":1.5}`

	tests := []struct {
		name            string
		body            []byte
		contentEncoding string
		wantStatus      int
		wantCalled      bool
		wantBody        string
	}{
		{
			name:            "gzipped body is decompressed",
			body:            gzipBytes(t, []byte(body)),
			contentEncoding: "gzip",
			wantStatus:      http.StatusOK,
			wantCalled:      true,
			wantBody:        body,
		},
		{
			name:       "plain body passes through",
			body:       []byte(body),
			wantStatus: http.StatusOK,
			wantCalled: true,
			wantBody:   body,
		},
		{
			name:            "invalid gzip is rejected",
			body:            []byte("garbage"),
			contentEncoding: "gzip",
			wantStatus:      http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var (
				called      bool
				gotBody     []byte
				gotEncoding string
			)
			next := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
				called = true
				gotEncoding = r.Header.Get("Content-Encoding")

				var err error
				gotBody, err = io.ReadAll(r.Body)
				assert.NoError(t, err)
			})

			req := httptest.NewRequest(http.MethodPost, "/update", bytes.NewReader(tt.body))
			if tt.contentEncoding != "" {
				req.Header.Set("Content-Encoding", tt.contentEncoding)
			}
			rec := httptest.NewRecorder()

			Decompress(next).ServeHTTP(rec, req)

			assert.Equal(t, tt.wantStatus, rec.Code)
			assert.Equal(t, tt.wantCalled, called)
			if tt.wantCalled {
				assert.Equal(t, tt.wantBody, string(gotBody))
				assert.Empty(t, gotEncoding)
			}
		})
	}
}
