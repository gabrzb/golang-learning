package web

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestEx1NewHandler(t *testing.T) {
	tests := []struct {
		method, path string
		status       int
		body         string
	}{
		{"GET", "/hello/Ana", 200, "Hello, Ana!"},
		{"POST", "/hello/Ana", 405, ""},
		{"GET", "/other", 404, ""},
	}
	for _, tt := range tests {
		rec := httptest.NewRecorder()
		NewHandler().ServeHTTP(rec, httptest.NewRequest(tt.method, tt.path, nil))
		if rec.Code != tt.status {
			t.Errorf("%s %s: status %d; want %d", tt.method, tt.path, rec.Code, tt.status)
		}
		if tt.body != "" && rec.Body.String() != tt.body {
			t.Errorf("%s %s: body %q; want %q", tt.method, tt.path, rec.Body, tt.body)
		}
	}
}

func TestEx2RequireToken(t *testing.T) {
	calls := 0
	handler := RequireToken("secret", http.HandlerFunc(func(http.ResponseWriter, *http.Request) { calls++ }))
	for header, want := range map[string]int{"Bearer secret": 200, "Bearer other": 401, "": 401} {
		calls = 0
		req := httptest.NewRequest("GET", "/", nil)
		req.Header.Set("Authorization", header)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Errorf("Authorization %q: status %d; want %d", header, rec.Code, want)
		}
		if passed := calls == 1; passed != (want == 200) {
			t.Errorf("Authorization %q: next ran %d times", header, calls)
		}
	}
}

func TestEx3GetJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/user" {
			w.WriteHeader(http.StatusNotFound)
		}
		fmt.Fprint(w, `{"name": "Ana"}`)
	}))
	defer server.Close()

	var user struct{ Name string }
	if err := GetJSON(t.Context(), server.Client(), server.URL+"/user", &user); err != nil {
		t.Fatal(err)
	}
	if user.Name != "Ana" {
		t.Errorf("name = %q; want \"Ana\"", user.Name)
	}
	if err := GetJSON(t.Context(), server.Client(), server.URL+"/none", &user); err == nil {
		t.Error("a 404 gave no error")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := GetJSON(ctx, server.Client(), server.URL+"/user", &user); !errors.Is(err, context.Canceled) {
		t.Errorf("err = %v; want context.Canceled", err)
	}
}
