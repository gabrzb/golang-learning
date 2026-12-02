package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// httptest.NewRecorder captures the response, so tests need no real network.
func do(t *testing.T, h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestCreateAndGetTodo(t *testing.T) {
	h := NewHandler(NewStore())

	rec := do(t, h, "POST", "/todos", `{"title":"learn go"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST status = %d; want 201", rec.Code)
	}

	rec = do(t, h, "GET", "/todos/1", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET status = %d; want 200", rec.Code)
	}
	var got Todo
	json.NewDecoder(rec.Body).Decode(&got)
	if got.ID != 1 || got.Title != "learn go" {
		t.Errorf("todo = %+v", got)
	}
}

func TestErrors(t *testing.T) {
	h := NewHandler(NewStore())
	tests := []struct {
		name, method, path, body string
		want                     int
	}{
		{"bad json", "POST", "/todos", `{`, http.StatusBadRequest},
		{"missing title", "POST", "/todos", `{}`, http.StatusBadRequest},
		{"bad id", "GET", "/todos/abc", "", http.StatusBadRequest},
		{"not found", "GET", "/todos/99", "", http.StatusNotFound},
		{"wrong method", "DELETE", "/todos/1", "", http.StatusMethodNotAllowed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if rec := do(t, h, tt.method, tt.path, tt.body); rec.Code != tt.want {
				t.Errorf("status = %d; want %d", rec.Code, tt.want)
			}
		})
	}
}
