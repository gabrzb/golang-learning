package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestFetchTodo(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(fakeAPI))
	defer srv.Close()

	got, err := fetchTodo(context.Background(), srv.Client(), srv.URL, 1)
	if err != nil || got.ID != 1 {
		t.Errorf("fetchTodo(1) = %+v, %v", got, err)
	}
	if _, err := fetchTodo(context.Background(), srv.Client(), srv.URL, 99); err == nil {
		t.Error("fetchTodo(99) returned no error for a 404")
	}
}

func TestCreateTodo(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(fakeAPI))
	defer srv.Close()

	got, err := createTodo(context.Background(), srv.Client(), srv.URL, "x")
	if err != nil || got.ID != 2 || got.Title != "x" {
		t.Errorf("createTodo = %+v, %v", got, err)
	}
}

func TestFetchTodoRespectsContext(t *testing.T) {
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(time.Second):
		case <-r.Context().Done():
		}
	}))
	defer slow.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if _, err := fetchTodo(ctx, slow.Client(), slow.URL, 1); err == nil {
		t.Error("expected a timeout error")
	}
}
