# 24 HTTP Client

Calling another service over HTTP takes a few lines in Go, and a few defaults make those lines fragile. This lesson writes a client for the todo API with the habits that keep it reliable. It starts a local `httptest.Server` that imitates the API, so it runs offline.

## A client with a timeout

`http.Get(url)` uses `http.DefaultClient`, which has no timeout. If the server stops responding, your program waits forever. Create your own client:

```go
client := &http.Client{Timeout: 5 * time.Second}
```

Create it once and reuse it. The client keeps a pool of open connections, and reusing them saves a TCP and TLS handshake on every request.

## Building the request

`http.NewRequestWithContext` builds a request tied to a context (lesson 18), so the caller can cancel it or give it a deadline. Set headers on the request, then send it with `client.Do`:

```go
req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
req.Header.Set("Accept", "application/json")
resp, err := client.Do(req)
```

For a POST, encode the body first and pass it as an `io.Reader`. Set `Content-Type` so the server knows how to read it:

```go
body, _ := json.Marshal(Todo{Title: title})
req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
req.Header.Set("Content-Type", "application/json")
```

## Reading the response

Two mistakes show up in a lot of Go HTTP code.

The first is forgetting to close the body. The connection goes back to the pool only after you read and close the body, so every forgotten `Close` leaks one. Close it with `defer` right after checking the error:

```go
resp, err := client.Do(req)
if err != nil {
	return Todo{}, err
}
defer resp.Body.Close()
```

The second is trusting `err == nil`. `client.Do` returns an error only when the request could not complete: DNS failure, refused connection, timeout. A `404` or `500` is a valid HTTP response, so `err` is nil. Check the status code yourself:

```go
if resp.StatusCode != http.StatusOK {
	return Todo{}, fmt.Errorf("fetch todo %d: unexpected status %s", id, resp.Status)
}
```

Then decode the body straight from the stream with `json.NewDecoder(resp.Body)`.

## Testing a client

`httptest.NewServer` starts a real HTTP server on a local port and gives you its URL. The tests point `fetchTodo` at it and check three behaviors: a normal response, a 404 turning into an error, and a slow server cut off by a context timeout. The client takes `baseURL` as a parameter instead of a hardcoded constant, which is what makes this possible.

## Run it

```sh
go run ./24-http-client
go test ./24-http-client
```

To call a real API, start `go run ./23-http-server` in another terminal, set `baseURL` in `main.go` to `"http://localhost:8080"`, and remove the `httptest` lines.

## Further reading

- [net/http package: Client](https://pkg.go.dev/net/http#Client)
- [Go by Example: HTTP Client](https://gobyexample.com/http-client)
- [httptest package](https://pkg.go.dev/net/http/httptest)
