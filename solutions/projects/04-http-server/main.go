// Command httpserver delivers the files of a folder over HTTP. It is for
// learning and must not be exposed to the web.
package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"net"
	"net/netip"
	"os"
	"strings"
	"time"
)

const (
	maxHeader = 8 * 1024
	timeout   = 5 * time.Second
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) < 1 || len(args) > 2 {
		return fmt.Errorf("use: httpserver <folder> [address]")
	}
	folder, address := args[0], "127.0.0.1:7878"
	if len(args) == 2 {
		address = args[1]
	}

	info, err := os.Stat(folder)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("%s isn't a folder", folder)
	}
	parsed, err := netip.ParseAddrPort(address)
	if err != nil {
		return err
	}
	if !parsed.Addr().IsLoopback() {
		return fmt.Errorf("%s is visible to the network, use 127.0.0.1", address)
	}

	listener, err := net.Listen("tcp", address)
	if err != nil {
		return err
	}
	fmt.Printf("Listening on http://%s\n", listener.Addr())

	pool := NewPool(16)
	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Println("connection failed:", err)
			time.Sleep(10 * time.Millisecond) // out of file descriptors, for example
			continue
		}
		pool.Execute(func() {
			defer conn.Close()
			if err := handle(conn, folder); err != nil {
				log.Println("connection failed:", err)
			}
		})
	}
}

func handle(conn net.Conn, folder string) error {
	if err := conn.SetDeadline(time.Now().Add(timeout)); err != nil {
		return err
	}
	line, ok, err := readRequest(conn)
	if err != nil {
		return err
	}

	request, valid := ParseRequest(line)
	switch {
	case !ok || !valid:
		err = respondText(conn, "400 Bad Request", "")
	case request.Method != "GET":
		err = respondText(conn, "405 Method Not Allowed", "Allow: GET\r\n")
	default:
		err = respondFile(conn, folder, request.Target)
	}
	if err != nil {
		return err
	}
	return finish(conn)
}

// readRequest returns the first line, after reading all the headers. It gives
// false when they don't end within the limit.
func readRequest(conn net.Conn) (first string, ok bool, err error) {
	reader := bufio.NewReader(io.LimitReader(conn, maxHeader))
	for number := 0; ; number++ {
		line, err := reader.ReadString('\n')
		if err == io.EOF {
			return "", false, nil
		}
		if err != nil {
			return "", false, err
		}
		line = strings.TrimRight(line, "\r\n")
		if number == 0 {
			first = line
		}
		if line == "" {
			return first, true, nil
		}
	}
}

func respondFile(w io.Writer, folder, target string) error {
	path, ok := Resolve(folder, target)
	if !ok {
		return respondText(w, "404 Not Found", "")
	}
	body, err := os.ReadFile(path)
	if err != nil {
		return respondText(w, "404 Not Found", "")
	}
	return respond(w, "200 OK", ContentType(path), "", body)
}

func respondText(w io.Writer, status, headers string) error {
	return respond(w, status, "text/plain; charset=utf-8", headers, []byte(status+"\n"))
}

func respond(w io.Writer, status, contentType, headers string, body []byte) error {
	_, err := fmt.Fprintf(w, "HTTP/1.1 %s\r\nContent-Type: %s\r\nContent-Length: %d\r\n%sConnection: close\r\n\r\n%s",
		status, contentType, len(body), headers, body)
	return err
}

// finish says the response is over and reads what the client still had to send.
// Closing with unread data can make the system discard the response.
func finish(conn net.Conn) error {
	if tcp, ok := conn.(*net.TCPConn); ok {
		if err := tcp.CloseWrite(); err != nil {
			return err
		}
	}
	_, err := io.Copy(io.Discard, io.LimitReader(conn, 64*1024))
	return err
}
