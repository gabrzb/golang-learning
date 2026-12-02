# 22 JSON

Most programs exchange data as JSON: config files, API requests, API responses. The `encoding/json` package converts between JSON and Go values, and struct tags control the mapping.

## Encoding

`json.Marshal` turns a Go value into JSON bytes:

```go
data, err := json.Marshal(u)
fmt.Println(string(data))
```

Structs become objects, slices become arrays, maps with string keys become objects, `time.Time` becomes an RFC 3339 string. Only exported fields take part. A lowercase field is invisible to the `json` package, because it lives in another package. `json.MarshalIndent` produces the same output with line breaks and indentation.

## Struct tags

Go field names are `CamelCase`; JSON keys are often `snake_case` or `camelCase`. A struct tag, the string in backticks after the field type, sets the key:

```go
type User struct {
	ID        int       `json:"id"`
	Email     string    `json:"email,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	Password  string    `json:"-"`
}
```

`omitempty` drops the field when it holds the zero value. `-` skips the field in both directions, which keeps `Password` out of every response. `TestUserJSONTags` checks both.

## Decoding

`json.Unmarshal` goes the other way. Pass a pointer, so it can fill your value:

```go
var u User
err := json.Unmarshal(data, &u)
```

Keys in the JSON that match no field get ignored. Fields with no matching key keep their zero values. Matching ignores case, so `"Name"` and `"name"` both fill `Name`.

Ignoring unknown keys keeps old clients working when an API adds fields. For input you control, like a config file, a typo would go unnoticed. `DisallowUnknownFields` on a `Decoder` turns unknown keys into an error, as the last example in `main.go` shows with `"nmae"`.

## Unknown shapes

When you do not know the structure in advance, decode into `map[string]any`. Objects become maps, arrays become `[]any`, and numbers become `float64`, even whole ones like `3`. You then need type assertions to use the values. Prefer a struct whenever you know the shape.

## Streaming

`Marshal` and `Unmarshal` work on byte slices in memory. `json.NewDecoder(r)` reads from any `io.Reader` and `json.NewEncoder(w)` writes to any `io.Writer` (lesson 21). Use them with HTTP bodies and files. A Decoder can also read several JSON values one after another, which `main.go` does with `dec.More()`.

## Run it

```sh
go run ./22-json
go test ./22-json
```

Rename the `Name` field to `name` and run it. The field disappears from the output, because the `json` package can no longer see it.

## Further reading

- [JSON and Go](https://go.dev/blog/json)
- [encoding/json package](https://pkg.go.dev/encoding/json)
- [Go by Example: JSON](https://gobyexample.com/json)
