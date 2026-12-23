package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"time"
)

type Todo struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
}

func main() {
	// A local test server keeps this example offline. Point baseURL at a real API to try one.
	srv := httptest.NewServer(http.HandlerFunc(fakeAPI))
	defer srv.Close()
	baseURL := srv.URL

	// http.DefaultClient has no timeout. Create your own client.
	client := &http.Client{Timeout: 5 * time.Second}

	ctx := context.Background()
	todo, err := fetchTodo(ctx, client, baseURL, 1)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("fetched: %+v\n", todo)

	if _, err := fetchTodo(ctx, client, baseURL, 99); err != nil {
		fmt.Println("error:", err)
	}

	created, err := createTodo(ctx, client, baseURL, "write tests")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("created: %+v\n", created)
}

func fetchTodo(ctx context.Context, client *http.Client, baseURL string, id int) (Todo, error) {
	// NewRequestWithContext lets the caller cancel the request.
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("%s/todos/%d", baseURL, id), nil)
	if err != nil {
		return Todo{}, err
	}
	req.Header.Set("Accept", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return Todo{}, err
	}
	defer resp.Body.Close() // always close the body, or the connection leaks

	// A 404 or 500 is not an error for client.Do. Check the status yourself.
	if resp.StatusCode != http.StatusOK {
		return Todo{}, fmt.Errorf("fetch todo %d: unexpected status %s", id, resp.Status)
	}

	var t Todo
	if err := json.NewDecoder(resp.Body).Decode(&t); err != nil {
		return Todo{}, fmt.Errorf("decode todo: %w", err)
	}
	return t, nil
}

func createTodo(ctx context.Context, client *http.Client, baseURL, title string) (Todo, error) {
	body, err := json.Marshal(Todo{Title: title})
	if err != nil {
		return Todo{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+"/todos", bytes.NewReader(body))
	if err != nil {
		return Todo{}, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return Todo{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		return Todo{}, fmt.Errorf("create todo: unexpected status %s", resp.Status)
	}
	var t Todo
	err = json.NewDecoder(resp.Body).Decode(&t)
	return t, err
}

func fakeAPI(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.Method == http.MethodGet && r.URL.Path == "/todos/1":
		json.NewEncoder(w).Encode(Todo{ID: 1, Title: "learn go"})
	case r.Method == http.MethodPost && r.URL.Path == "/todos":
		var t Todo
		json.NewDecoder(r.Body).Decode(&t)
		t.ID = 2
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(t)
	default:
		http.NotFound(w, r)
	}
}
