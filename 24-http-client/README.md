# 24 HTTP Client

```sh
go run ./24-http-client
go test ./24-http-client
```

The lesson starts a local `httptest.Server`, so it runs offline. Swap `baseURL` for a real API to try one.

- Create an `http.Client` with a `Timeout`. `http.Get` and `http.DefaultClient` wait forever.
- Build requests with `http.NewRequestWithContext` so callers can cancel them.
- `client.Do` returns an error only for network failures. Check `resp.StatusCode` yourself.
- Close `resp.Body` with `defer` right after the error check.
- Decode with `json.NewDecoder(resp.Body)`. Send JSON with `bytes.NewReader(body)` and a `Content-Type` header.
- `httptest.NewServer` gives tests a real server on a local port.

## Links

- [net/http package: Client](https://pkg.go.dev/net/http#Client)
- [Go by Example: HTTP Client](https://gobyexample.com/http-client)
- [httptest package](https://pkg.go.dev/net/http/httptest)
