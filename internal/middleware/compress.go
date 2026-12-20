package middleware

import (
	"compress/gzip"
	"errors"
	"io"
	"mime"
	"net/http"
	"strconv"
	"strings"
)

// gzipResponseWriter compresses the response body with gzip
// when its Content-Type is one of compressibleTypes.
type gzipResponseWriter struct {
	http.ResponseWriter
	gz      *gzip.Writer
	decided bool
}

// compressibleTypes lists the media types whose responses are compressed.
var compressibleTypes = map[string]struct{}{
	"application/json": {},
	"text/html":        {},
}

func (w *gzipResponseWriter) WriteHeader(code int) {
	w.decide(code)
	w.ResponseWriter.WriteHeader(code)
}

func (w *gzipResponseWriter) Write(p []byte) (int, error) {
	if !w.decided {
		w.WriteHeader(http.StatusOK)
	}
	if w.gz != nil {
		return w.gz.Write(p)
	}

	return w.ResponseWriter.Write(p)
}

// decide chooses once, before the response headers are sent,
// whether to compress the body, based on the Content-Type the handler set.
func (w *gzipResponseWriter) decide(code int) {
	if w.decided {
		return
	}

	w.decided = true
	h := w.Header()
	mediaType, _, err := mime.ParseMediaType(h.Get("Content-Type"))
	if err != nil {
		return
	}

	if _, ok := compressibleTypes[mediaType]; !ok {
		return
	}

	h.Set("Content-Encoding", "gzip")
	h.Del("Content-Length")
	w.gz = gzip.NewWriter(w.ResponseWriter)
}

// Compress returns middleware that gzips JSON and HTML responses
// for clients that send Accept-Encoding: gzip.
func Compress(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !acceptsGzip(r.Header.Get("Accept-Encoding")) {
			next.ServeHTTP(w, r)
			return
		}

		w.Header().Add("Vary", "Accept-Encoding")
		gw := &gzipResponseWriter{ResponseWriter: w}
		next.ServeHTTP(gw, r)

		if gw.gz != nil {
			// The status and headers are already sent, so a Close error cannot reach the client.
			_ = gw.gz.Close()
		}
	})
}

// acceptsGzip reports whether an Accept-Encoding header allows gzip.
// An explicit gzip entry takes precedence over "*"; q=0 means "not acceptable".
func acceptsGzip(header string) bool {
	gzipQ, anyQ := -1.0, -1.0
	for part := range strings.SplitSeq(header, ",") {
		name, params, _ := strings.Cut(part, ";")
		q := 1.0
		if v, ok := strings.CutPrefix(strings.TrimSpace(params), "q="); ok {
			q, _ = strconv.ParseFloat(v, 64)
		}

		switch strings.ToLower(strings.TrimSpace(name)) {
		case "gzip":
			gzipQ = q
		case "*":
			anyQ = q
		}
	}

	if gzipQ >= 0 {
		return gzipQ > 0
	}

	return anyQ > 0
}

type gzipRequestReader struct {
	*gzip.Reader
	body io.ReadCloser
}

func (r *gzipRequestReader) Close() error {
	return errors.Join(r.Reader.Close(), r.body.Close())
}

func Decompress(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.Header.Get("Content-Encoding"), "gzip") {
			next.ServeHTTP(w, r)
			return
		}

		zr, err := gzip.NewReader(r.Body)
		if err != nil {
			http.Error(w, "invalid gzip body", http.StatusBadRequest)
			return
		}

		body := &gzipRequestReader{
			body:   r.Body,
			Reader: zr,
		}

		defer func() { _ = body.Close() }()
		r.Body = body
		r.Header.Del("Content-Encoding")
		r.ContentLength = -1
		next.ServeHTTP(w, r)
	})
}
