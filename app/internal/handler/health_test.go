package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealth(t *testing.T) {
	w := httptest.NewRecorder()
	New(func(context.Context) error { panic("unexpected database check") }).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if w.Code != http.StatusOK || w.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("unexpected status or content type: %d %q", w.Code, w.Header().Get("Content-Type"))
	}
	var body map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil || len(body) != 1 || body["status"] != "ok" {
		t.Fatalf("unexpected response: %q, %v", w.Body.String(), err)
	}
}

func TestHealthUnsupportedMethods(t *testing.T) {
	for _, method := range []string{http.MethodHead, http.MethodPost, http.MethodOptions} {
		t.Run(method, func(t *testing.T) {
			w := httptest.NewRecorder()
			New(func(context.Context) error { panic("unexpected database check") }).ServeHTTP(w, httptest.NewRequest(method, "/healthz", nil))
			if w.Code != http.StatusMethodNotAllowed || w.Header().Get("Allow") != http.MethodGet ||
				w.Header().Get("Content-Type") != "application/json" {
				t.Fatalf("unexpected response: %d %v", w.Code, w.Header())
			}
			if method == http.MethodHead {
				return
			}
			var body struct {
				Error struct {
					Code    string
					Message string
				}
			}
			if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil ||
				body.Error.Code != "METHOD_NOT_ALLOWED" || body.Error.Message == "" {
				t.Fatalf("unexpected error body: %q, %v", w.Body.String(), err)
			}
		})
	}
}

func TestUnknownRoutes(t *testing.T) {
	for _, path := range []string{"/unknown", "/api/v1/services"} {
		t.Run(path, func(t *testing.T) {
			w := httptest.NewRecorder()
			New(func(context.Context) error { panic("unexpected database check") }).ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
			if w.Code != http.StatusNotFound || w.Header().Get("Content-Type") != "application/json" {
				t.Fatalf("unexpected response for %s: %d %v", path, w.Code, w.Header())
			}
			var body struct {
				Error struct {
					Code    string
					Message string
				}
			}
			if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil ||
				body.Error.Code != "SERVICE_NOT_FOUND" || body.Error.Message == "" {
				t.Fatalf("unexpected error body: %q, %v", w.Body.String(), err)
			}
		})
	}
}
