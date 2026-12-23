// Package web has the exercises of stage 13.
package web

import (
	"context"
	"net/http"
)

// Exercise 1: answer GET /hello/{name} with "Hello, <name>!". The ServeMux
// already takes care of the other paths and methods.
func NewHandler() http.Handler {
	// TODO: write your solution.
	return http.NotFoundHandler()
}

// Exercise 2: only let a request through to next when it has the header
// "Authorization: Bearer <token>". Answer the others with 401.
func RequireToken(token string, next http.Handler) http.Handler {
	// TODO: write your solution.
	return next
}

// Exercise 3: make a GET request with the context and decode the JSON of the
// response into out. A status other than 200 is an error. Close the body.
func GetJSON(ctx context.Context, client *http.Client, url string, out any) error {
	// TODO: write your solution.
	return nil
}
