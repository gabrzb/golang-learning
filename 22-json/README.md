# 22 JSON

```sh
go run ./22-json
go test ./22-json
```

- `json.Marshal(v)` turns a value into JSON bytes. `json.Unmarshal(data, &v)` fills `v` from JSON.
- Only exported (uppercase) fields take part. Tags rename them: `` `json:"created_at"` ``.
- `omitempty` drops zero values. `json:"-"` skips the field.
- Unknown keys are ignored unless you call `DisallowUnknownFields` on a `Decoder`.
- `map[string]any` holds JSON of unknown shape. Numbers decode as `float64`.
- `json.NewDecoder(r)` and `json.NewEncoder(w)` stream from readers and to writers, such as HTTP bodies.
- `time.Time` encodes as an RFC 3339 string.

## Links

- [JSON and Go](https://go.dev/blog/json)
- [Go by Example: JSON](https://gobyexample.com/json)
- [encoding/json package](https://pkg.go.dev/encoding/json)
