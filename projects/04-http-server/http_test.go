package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseRequest(t *testing.T) {
	for line, want := range map[string]Request{
		"GET /a/b?c=d HTTP/1.1": {"GET", "/a/b?c=d"},
		"POST / HTTP/1.0":       {"POST", "/"},
	} {
		if got, ok := ParseRequest(line); got != want || !ok {
			t.Errorf("ParseRequest(%q) = %v, %v; want %v, true", line, got, ok, want)
		}
	}
	for _, line := range []string{
		"", "GET", "GET /", " / HTTP/1.1", "GET / HTTP/2", "GET page HTTP/1.1",
		"GET  / HTTP/1.1", "GET / HTTP/1.1 more",
	} {
		if got, ok := ParseRequest(line); ok {
			t.Errorf("ParseRequest(%q) = %v, true; want false", line, got)
		}
	}
}

func TestContentType(t *testing.T) {
	for path, want := range map[string]string{
		"a/index.html": "text/html; charset=utf-8",
		"style.css":    "text/css; charset=utf-8",
		"app.js":       "text/javascript; charset=utf-8",
		"notes.txt":    "text/plain; charset=utf-8",
		"logo.png":     "image/png",
		"logo.svg":     "image/svg+xml",
		"data.bin":     "application/octet-stream",
		"no-extension": "application/octet-stream",
	} {
		if got := ContentType(path); got != want {
			t.Errorf("ContentType(%q) = %q; want %q", path, got, want)
		}
	}
}

// newSite creates base/site, which is served, and base/secret.txt, which must
// stay out of reach.
func newSite(t *testing.T) (base string) {
	t.Helper()
	base = t.TempDir()
	if err := os.MkdirAll(filepath.Join(base, "site", "docs"), 0o755); err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string]string{
		"secret.txt":           "secret",
		"site/index.html":      "home",
		"site/docs/index.html": "docs",
		"site/docs/a.txt":      "a",
	} {
		if err := os.WriteFile(filepath.Join(base, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return base
}

func TestResolveFindsFiles(t *testing.T) {
	root := filepath.Join(newSite(t), "site")
	for target, want := range map[string]string{
		"/":                   "home",
		"/?a=b/":              "home",
		"/index.html":         "home",
		"/docs/":              "docs",
		"/docs/a.txt?v=2":     "a",
		"/docs/../index.html": "home",
	} {
		path, ok := Resolve(root, target)
		if !ok {
			t.Errorf("Resolve(%q) found nothing", target)
			continue
		}
		if got, err := os.ReadFile(path); string(got) != want || err != nil {
			t.Errorf("Resolve(%q) leads to %q, %v; want %q", target, got, err, want)
		}
	}
	for _, target := range []string{"/nothing", "/docs"} {
		if path, ok := Resolve(root, target); ok {
			t.Errorf("Resolve(%q) = %q; want nothing", target, path)
		}
	}
}

func TestResolveNeverLeavesTheFolder(t *testing.T) {
	base := newSite(t)
	root := filepath.Join(base, "site")
	if err := os.Symlink(filepath.Join(base, "secret.txt"), filepath.Join(root, "link.txt")); err != nil {
		t.Skip("this system doesn't allow symbolic links:", err)
	}
	for _, target := range []string{
		"/../secret.txt",
		"/docs/../../secret.txt",
		"/../site/../secret.txt",
		"/" + filepath.Join(base, "secret.txt"),
		"/link.txt",
	} {
		if path, ok := Resolve(root, target); ok {
			t.Errorf("Resolve(%q) = %q; want nothing", target, path)
		}
	}
}
