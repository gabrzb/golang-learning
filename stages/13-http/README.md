# 13. HTTP

The standard library has a server and a client that are used in production as they are. What you need to learn is what they don't do for you: timeouts, closing the body and checking the status.

## Notes

1. [HTTP Server](01-http-server.md): routes, handlers and middleware
2. [HTTP Client](02-http-client.md): requests, timeouts and responses

## Predict first

Decide whether each snippet compiles and what it prints. Then check on your machine and in the [solutions](../../solutions/13-http/README.md).

**A**

```go
rec := httptest.NewRecorder()
rec.WriteHeader(404)
rec.WriteHeader(200)
fmt.Println(rec.Code)
```

**B**

```go
server := httptest.NewServer(http.NotFoundHandler())
defer server.Close()
_, err := http.Get(server.URL)
fmt.Println(err)
```

## Exercises

There are three exercises in [exercises.go](exercises.go). The tests use `httptest`, so nothing leaves your machine.

```bash
go test ./stages/13-http
go test ./stages/13-http -run Ex1   # only the first one
```

## Further reading

- [net/http package](https://pkg.go.dev/net/http)
- [Routing Enhancements for Go 1.22](https://go.dev/blog/routing-enhancements)
- [httptest package](https://pkg.go.dev/net/http/httptest)
- [net/http package: Client](https://pkg.go.dev/net/http#Client)
- [Go by Example: HTTP Client](https://gobyexample.com/http-client)
- [httptest package](https://pkg.go.dev/net/http/httptest)
