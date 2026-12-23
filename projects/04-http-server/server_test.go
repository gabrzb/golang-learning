package main

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// These tests start the real program on a free port and talk to it through TCP.
// The test binary starts itself again with RUN_MAIN set, which calls main.
func TestMain(m *testing.M) {
	if os.Getenv("RUN_MAIN") != "" {
		main()
		return
	}
	os.Exit(m.Run())
}

func command(args ...string) *exec.Cmd {
	cmd := exec.Command(os.Args[0], args...)
	cmd.Env = append(os.Environ(), "RUN_MAIN=1")
	return cmd
}

// firstLine starts the program and returns the first line it prints. The
// program is ended along with the test.
func firstLine(t *testing.T, cmd *exec.Cmd) string {
	t.Helper()
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cmd.Process.Kill()
		cmd.Wait()
	})
	line, _ := bufio.NewReader(stdout).ReadString('\n')
	return strings.TrimSpace(line)
}

type server struct {
	t       *testing.T
	address string
}

func start(t *testing.T) server {
	t.Helper()
	line := firstLine(t, command("site", "127.0.0.1:0"))
	address, ok := strings.CutPrefix(line, "Listening on http://")
	if !ok {
		t.Fatalf("unexpected first line: %q", line)
	}
	return server{t, address}
}

func (s server) connect() net.Conn {
	s.t.Helper()
	conn, err := net.Dial("tcp", s.address)
	if err != nil {
		s.t.Fatal(err)
	}
	s.t.Cleanup(func() { conn.Close() })
	conn.SetDeadline(time.Now().Add(10 * time.Second))
	return conn
}

// send returns the head and the body of the response.
func (s server) send(request string) (head, body string) {
	s.t.Helper()
	conn := s.connect()
	if _, err := io.WriteString(conn, request); err != nil {
		s.t.Fatal(err)
	}
	response, err := io.ReadAll(conn)
	if err != nil {
		s.t.Fatal(err)
	}
	head, body, ok := strings.Cut(string(response), "\r\n\r\n")
	if !ok {
		s.t.Fatalf("the response has no empty line: %q", response)
	}
	return head + "\r\n", body
}

func (s server) get(target string) (head, body string) {
	s.t.Helper()
	return s.send("GET " + target + " HTTP/1.1\r\nHost: test\r\n\r\n")
}

func wantHead(t *testing.T, head, status string, headers ...string) {
	t.Helper()
	if !strings.HasPrefix(head, "HTTP/1.1 "+status+"\r\n") {
		t.Errorf("want status %q, got:\n%s", status, head)
	}
	for _, header := range headers {
		if !strings.Contains(head, "\r\n"+header+"\r\n") {
			t.Errorf("want header %q, got:\n%s", header, head)
		}
	}
}

func TestServerDeliversFiles(t *testing.T) {
	s := start(t)
	for target, file := range map[string]struct{ path, contentType string }{
		"/":          {"site/index.html", "text/html; charset=utf-8"},
		"/style.css": {"site/style.css", "text/css; charset=utf-8"},
	} {
		want, err := os.ReadFile(file.path)
		if err != nil {
			t.Fatal(err)
		}
		head, body := s.get(target)
		wantHead(t, head, "200 OK", "Content-Type: "+file.contentType, fmt.Sprintf("Content-Length: %d", len(want)))
		if body != string(want) {
			t.Errorf("GET %s: body %q; want %q", target, body, want)
		}
	}
}

func TestServerAnswersErrors(t *testing.T) {
	s := start(t)
	for _, target := range []string{"/nothing", "/../main.go"} {
		head, _ := s.get(target)
		wantHead(t, head, "404 Not Found")
	}
	head, _ := s.send("DELETE / HTTP/1.1\r\nHost: test\r\n\r\n")
	wantHead(t, head, "405 Method Not Allowed", "Allow: GET")
	head, _ = s.send("what is this\r\n\r\n")
	wantHead(t, head, "400 Bad Request")
}

func TestServerRefusesHugeHeaders(t *testing.T) {
	s := start(t)
	head, _ := s.send("GET / HTTP/1.1\r\nX: " + strings.Repeat("a", 10*1024) + "\r\n\r\n")
	wantHead(t, head, "400 Bad Request")
}

func TestServerSilentClientDoesNotStopTheOthers(t *testing.T) {
	s := start(t)
	silent := s.connect()

	begin := time.Now()
	head, _ := s.get("/")
	wantHead(t, head, "200 OK")
	if time.Since(begin) > 3*time.Second {
		t.Error("the response waited for the silent client")
	}
	// It is disconnected in the end, with or without a response.
	if _, err := io.ReadAll(silent); err != nil {
		t.Errorf("the silent client was not disconnected: %v", err)
	}
}

func TestServerSurvivesConnectionsThatFail(t *testing.T) {
	s := start(t)
	for range 20 {
		conn := s.connect()
		io.WriteString(conn, "GET / HT")
		conn.Close()
		s.connect().Close()
	}
	head, _ := s.get("/")
	wantHead(t, head, "200 OK")
}

func TestServerRefusesInvalidArguments(t *testing.T) {
	// If one of them is accepted, the program is ended right away: this test
	// never leaves a port open to the network.
	for _, args := range [][]string{
		{},
		{"this-folder-does-not-exist"},
		{"site", "not an address"},
		{"site", "0.0.0.0:0"},
		{"site", "[::]:0"},
		{"site", "192.168.0.1:0"},
	} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			var stderr strings.Builder
			cmd := command(args...)
			cmd.Stderr = &stderr
			if line := firstLine(t, cmd); line != "" {
				t.Fatalf("it was accepted: %q", line)
			}
			cmd.Wait()
			if code := cmd.ProcessState.ExitCode(); code != 1 || stderr.Len() == 0 {
				t.Errorf("exited with %d and %q; want 1 and a message", code, stderr.String())
			}
		})
	}
}
