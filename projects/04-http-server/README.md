# Final project: HTTP server

A server that delivers the files of a folder to a browser, **without `net/http`**: you read and write the text of the protocol over a TCP connection from the `net` package. It brings together almost the whole path: goroutines, channels, files, errors, time and tests. After it, you will know what `net/http` does for you.

```text
$ httpserver site
Listening on http://127.0.0.1:7878
```

Open the address, and the page in `site/` should appear.

**It is for learning and must not be exposed to the web.** It has no encryption, no authentication and little defense against abuse. That is why it only accepts addresses of your own machine (requirement 11). Don't get around this with a proxy, a tunnel or port forwarding.

## The parts

One goroutine accepts the connections and hands each one to a **pool**: a fixed group of goroutines that take jobs from a queue. Goroutines are cheap, and `net/http` starts one per connection, but each connection also takes a file descriptor and memory for the response. The pool puts a limit on that.

An HTTP request is text. The first line has the method, the target and the version. Headers follow, one per line, until an empty line. Each line ends with `\r\n`:

```text
GET /style.css HTTP/1.1
Host: 127.0.0.1:7878

```

The response has the same shape, with the content after the empty line:

```text
HTTP/1.1 200 OK
Content-Type: text/css; charset=utf-8
Content-Length: 77
Connection: close

body { ... }
```

## Requirements

**Functions**, in [pool.go](pool.go) and [http.go](http.go). The comments describe each one:

1. `Pool` runs jobs on a fixed number of goroutines. `Close` waits for the jobs already accepted, and a job that panics doesn't take a goroutine away from the pool.
2. `ParseRequest` understands the first line of the request.
3. `Resolve` finds the file for a target and **never** leaves the folder being served.
4. `ContentType` chooses the type by the extension.

**Program**, in [main.go](main.go):

5. Use: `httpserver <folder> [address]`. The default address is `127.0.0.1:7878`.
6. When it is ready, it prints `Listening on http://<address>` with the real port. With port 0, the system picks a free one, and the tests depend on this.
7. `GET` for an existing file gets `200 OK`, with `Content-Type` and `Content-Length`.
8. A file that doesn't exist gets `404 Not Found`. Another method gets `405 Method Not Allowed`, with the header `Allow: GET`. Something that isn't HTTP gets `400 Bad Request`.
9. A client that connects and sends nothing doesn't stop the others, and is disconnected after 5 seconds. A request with more than 8 KB of headers gets 400.
10. A connection that fails doesn't bring the server down. An invalid folder or address ends the program with code 1 and an error message.
11. Only a loopback address is accepted, such as `127.0.0.1` or `[::1]`. Any other, including `0.0.0.0`, which means "every network of this machine", is an error like those of item 10. Check it **before** opening the port.

## Where to start

```bash
go test ./projects/04-http-server -run 'Parse|Content|Resolve'
go test ./projects/04-http-server -run Pool
go test ./projects/04-http-server -run Server
go run ./projects/04-http-server projects/04-http-server/site
```

1. `ParseRequest` and `ContentType`, which are small.
2. `Resolve`, with special care for `..`.
3. A server that answers one connection at a time. See it work in the browser.
4. `Pool`, and only then the server using it.

## Hints

<details>
<summary>The queue</summary>

A `chan func()` with a buffer. Each goroutine goes through it with `for job := range jobs`, which ends when the channel is closed and empty. A `sync.WaitGroup` tells when all of them are done.

</details>

<details>
<summary>Surviving a panic</summary>

`recover` ends the function that has the `defer`. If that function has the loop, the goroutine ends too. Put the `defer` in a function that runs a single job.

</details>

<details>
<summary>Never leaving the folder</summary>

Looking for `..` in the text isn't enough, because a symbolic link can also lead outside. `filepath.EvalSymlinks` returns the real path and fails if it doesn't exist. Apply it to the folder and to the file. Then `filepath.Rel` gives the path from one to the other, and `filepath.IsLocal` says whether it stays inside.

Comparing with `strings.HasPrefix` isn't enough: `/site-private` starts with `/site`.

</details>

<details>
<summary>Recognizing a loopback address</summary>

`netip.ParseAddrPort(address)`, from `net/netip`. Its `Addr()` has the method `IsLoopback()`.

</details>

<details>
<summary>Reading the request</summary>

`bufio.NewReader(io.LimitReader(conn, 8*1024))` reads line by line and stops at the limit. `conn.SetDeadline` avoids waiting forever.

You need to read all the headers, even without using them. If the connection is closed with data still to be read, the system may discard the response on its way.

</details>

## Checking it

Besides the tests, open the page in the browser and try with `curl`:

```bash
curl -i http://127.0.0.1:7878/
curl -i --path-as-is http://127.0.0.1:7878/../main.go   # must be 404
curl -i -X DELETE http://127.0.0.1:7878/                # must be 405
```

## Going further

- Answer `HEAD` requests.
- Decode addresses such as `/my%20file.txt`. Where does this need to happen, in relation to the check in `Resolve`?
- Send the file in pieces with `io.Copy`, without loading it into memory.
- Keep the connection open for more than one request (`keep-alive`).
- Replace the checks in `Resolve` with `os.Root`, which refuses paths that leave a folder.
- Rewrite it with `http.FileServer` and compare the size of the two versions.

The solution is in [solutions/projects/04-http-server](../../solutions/projects/04-http-server).
