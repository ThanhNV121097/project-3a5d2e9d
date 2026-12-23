package server

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func get(t *testing.T, ping func(context.Context) error, path string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
<<<<<<< refs/heads/feature/site-data-from-the-database-be
	Handler(nil, ping).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
=======
	Handler(ping, nil).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
>>>>>>> refs/heads/main
	return rec
}

func TestHealthzOK(t *testing.T) {
	rec := get(t, func(context.Context) error { return nil }, "/healthz")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"status":"ok"`) {
		t.Fatalf("got %d %s", rec.Code, rec.Body)
	}
}

func TestHealthzDatabaseDown(t *testing.T) {
	rec := get(t, func(context.Context) error { return errors.New("down") }, "/healthz")
	if rec.Code != http.StatusServiceUnavailable || !strings.Contains(rec.Body.String(), "UNAVAILABLE") {
		t.Fatalf("got %d %s", rec.Code, rec.Body)
	}
}

func TestUnknownPathIsEnvelope404(t *testing.T) {
	rec := get(t, nil, "/v1/nope")
	if rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), "NOT_FOUND") {
		t.Fatalf("got %d %s", rec.Code, rec.Body)
	}
}
