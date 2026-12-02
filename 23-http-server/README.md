# 23 HTTP Server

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

Stop the server with Ctrl+C. Port 8080 taken? Run `PORT=9090 go run ./23-http-server` (PowerShell: `$env:PORT=9090; go run ./23-http-server`).

- A handler has the signature `func(w http.ResponseWriter, r *http.Request)`.
- `http.ServeMux` routes by method and path: `"GET /todos/{id}"`. Read wildcards with `r.PathValue("id")`.
- Each request runs in its own goroutine. Guard shared state with a mutex.
- Middleware is a function that takes a handler and returns a new one.
- Set timeouts on `http.Server`. `http.ListenAndServe` alone has none.
- `srv.Shutdown(ctx)` stops new connections and waits for running requests.
- `httptest.NewRecorder` tests handlers without opening a port.

## Links

- [net/http package](https://pkg.go.dev/net/http)
- [Routing Enhancements for Go 1.22](https://go.dev/blog/routing-enhancements)
- [Go by Example: HTTP Server](https://gobyexample.com/http-server)
