// Package web has the exercises of stage 13.
package web

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// Exercise 1: answer GET /hello/{name} with "Hello, <name>!". The ServeMux
// already takes care of the other paths and methods.
func NewHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /hello/{name}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprintf(w, "Hello, %s!", r.PathValue("name"))
	})
	return mux
}

// Exercise 2: only let a request through to next when it has the header
// "Authorization: Bearer <token>". Answer the others with 401.
func RequireToken(token string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+token {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// Exercise 3: make a GET request with the context and decode the JSON of the
// response into out. A status other than 200 is an error. Close the body.
func GetJSON(ctx context.Context, client *http.Client, url string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("GET %s: unexpected status %s", url, resp.Status)
	}
	return json.NewDecoder(resp.Body).Decode(out)
}
