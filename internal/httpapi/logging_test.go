package httpapi

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestLogRequests(t *testing.T) {
	tests := []struct {
		name       string
		handler    http.HandlerFunc
		wantStatus int
	}{
		{"explicit status", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusTeapot) }, http.StatusTeapot},
		{"body only", func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte("hi")) }, http.StatusOK},
		{"nothing written", func(http.ResponseWriter, *http.Request) {}, http.StatusOK},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			previous := slog.Default()
			slog.SetDefault(slog.New(slog.NewJSONHandler(&buf, nil)))
			t.Cleanup(func() { slog.SetDefault(previous) })

			// The query string must stay out of the logs, as it can hold secrets.
			req := httptest.NewRequest(http.MethodPost, "/jobs?token=secret", nil)
			logRequests(tt.handler).ServeHTTP(httptest.NewRecorder(), req)

			// Unmarshal fails if there isn't exactly one line.
			var got struct {
				Method   string
				Path     string
				Status   int
				Duration *float64 `json:"duration_ms"`
			}
			if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
				t.Fatalf("want one JSON log line, got %q: %v", buf.String(), err)
			}
			if got.Method != http.MethodPost || got.Path != "/jobs" || got.Status != tt.wantStatus {
				t.Errorf("logged %+v, want POST /jobs %d", got, tt.wantStatus)
			}
			if got.Duration == nil || *got.Duration < 0 {
				t.Errorf("missing or negative duration in %q", buf.String())
			}
		})
	}
}
