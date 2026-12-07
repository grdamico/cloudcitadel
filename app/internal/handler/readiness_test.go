package handler

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestReadiness(t *testing.T) {
	tests := []struct {
		name   string
		method string
		ping   func(context.Context) error
		code   int
		body   string
	}{
		{
			name: "ready", method: http.MethodGet,
			ping: func(context.Context) error { return nil },
			code: 200, body: `{"status":"ready"}`,
		},
		{
			name: "unavailable", method: http.MethodGet,
			ping: func(context.Context) error { return errors.New("internal driver connection secret") },
			code: 503, body: `{"error":{"code":"SERVICE_UNAVAILABLE","message":"Service unavailable"}}`,
		},
		{
			name: "method", method: http.MethodPost,
			ping: func(context.Context) error { panic("must not ping") },
			code: 405, body: `{"error":{"code":"METHOD_NOT_ALLOWED","message":"Only GET is allowed"}}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			New(tt.ping).ServeHTTP(w, httptest.NewRequest(tt.method, "/readyz", nil))
			if w.Code != tt.code || w.Header().Get("Content-Type") != "application/json" || strings.TrimSpace(w.Body.String()) != tt.body {
				t.Fatalf("unexpected readiness response: %d %v %q", w.Code, w.Header(), w.Body)
			}
			if tt.code == 405 && w.Header().Get("Allow") != "GET" {
				t.Fatal("missing Allow: GET")
			}
		})
	}
}

func TestReadinessDeadline(t *testing.T) {
	w := httptest.NewRecorder()
	request, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	start := time.Now()
	New(func(ctx context.Context) error {
		deadline, ok := ctx.Deadline()
		if !ok || deadline.After(start.Add(2100*time.Millisecond)) {
			t.Fatal("missing two-second readiness deadline")
		}
		<-ctx.Done()
		return ctx.Err()
	}).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/readyz", nil).WithContext(request))
	if w.Code != http.StatusServiceUnavailable || time.Since(start) > 3*time.Second {
		t.Fatal("readiness did not fail within the expected bound")
	}
}
