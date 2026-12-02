# 03 Control Flow

```sh
go run ./03-control-flow
```

- `if` needs no parentheses and always needs braces. It can start with a short statement: `if v, err := f(); err != nil {}`.
- `switch` cases do not fall through. Use `fallthrough` when you want that.
- `for` covers every loop: classic, condition only, infinite and `range`.
- `range 10` counts from 0 to 9.
- Labels let `break` and `continue` act on an outer loop.

## Links

- [A Tour of Go: Flow control](https://go.dev/tour/flowcontrol/1)
- [Go by Example: For](https://gobyexample.com/for)
- [Go by Example: Switch](https://gobyexample.com/switch)
