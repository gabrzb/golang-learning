# 23 HTTP Server

The standard library includes a production-ready HTTP server. This lesson builds a small JSON API for todos with routing, a shared store, middleware and graceful shutdown, using only `net/http`.

## Handlers

A handler receives the request and writes the response:

```go
func(w http.ResponseWriter, r *http.Request)
```

`r` holds the method, URL, headers and body. You write the status code with `w.WriteHeader`, headers with `w.Header().Set`, and the body with `w.Write` or anything that accepts an `io.Writer`, like `json.NewEncoder(w)`. `writeJSON` in `main.go` wraps those three steps.

Set headers before `WriteHeader`, and `WriteHeader` before the body. Once the first byte of the body is out, the status and headers are fixed.

## Routing

`http.ServeMux` maps patterns to handlers. A pattern can include the method and wildcards:

```go
mux.HandleFunc("GET /todos", s.list)
mux.HandleFunc("POST /todos", s.create)
mux.HandleFunc("GET /todos/{id}", s.get)
```

Inside the handler, `r.PathValue("id")` returns the wildcard's text. When the path matches but the method does not, the mux answers `405 Method Not Allowed` on its own.

## Shared state

The server runs each request in its own goroutine. Two requests can create todos at the same moment, so `Store` guards its map with a mutex (lesson 17). Without it, `go test -race` reports a race and the map can get corrupted.

## Validating input

The request body comes from outside your program, so check it before using it. `create` rejects invalid JSON and a missing title with `400 Bad Request`; `get` rejects an id that is not a number. `http.Error` writes a plain-text error with a status code.

## Middleware

Middleware is a function that takes a handler and returns a new one that wraps it. `logRequests` records the start time, calls the next handler, then logs how long it took:

```go
func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %v", r.Method, r.URL.Path, time.Since(start))
	})
}
```

Authentication, panic recovery and compression all follow this shape. You stack them by wrapping one around another.

## Running the server safely

`http.ListenAndServe(":8080", h)` works, but it has no timeouts: a client that sends headers one byte per minute keeps a connection open forever. Create an `http.Server` and set at least `ReadHeaderTimeout`.

`main` also shuts down gracefully. It waits for Ctrl+C, then calls `srv.Shutdown`, which stops accepting new connections and waits for running requests to finish, up to the context's 5-second limit.

## Testing handlers

`httptest.NewRecorder` stands in for a `ResponseWriter` and records the response. Combined with `httptest.NewRequest`, it lets `main_test.go` call the handler directly, without opening a port. Each table case in `TestErrors` is one bad request and its expected status.

## Run it

```sh
go run ./23-http-server
go test ./23-http-server
```

In another terminal:

```sh
curl -X POST localhost:8080/todos -d '{"title":"learn go"}'
curl localhost:8080/todos
curl localhost:8080/todos/1
```

Stop the server with Ctrl+C. If port 8080 is taken, choose another: `PORT=9090 go run ./23-http-server` (PowerShell: `$env:PORT=9090; go run ./23-http-server`).

Add a `DELETE /todos/{id}` route and a test case for it.

## Further reading

- [net/http package](https://pkg.go.dev/net/http)
- [Routing Enhancements for Go 1.22](https://go.dev/blog/routing-enhancements)
- [httptest package](https://pkg.go.dev/net/http/httptest)
