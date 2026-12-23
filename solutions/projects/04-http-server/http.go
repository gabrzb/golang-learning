package main

import (
	"os"
	"path/filepath"
	"strings"
)

// Request is the first line of an HTTP request.
type Request struct {
	Method string
	Target string
}

// ParseRequest reads a line such as "GET /page HTTP/1.1", without the line
// break.
//
// There must be exactly three parts separated by one space. The method can't be
// empty, the target starts with "/", and the version is HTTP/1.0 or HTTP/1.1.
// Anything else gives false.
func ParseRequest(line string) (Request, bool) {
	parts := strings.Split(line, " ")
	if len(parts) != 3 {
		return Request{}, false
	}
	method, target, version := parts[0], parts[1], parts[2]
	if method == "" || !strings.HasPrefix(target, "/") || (version != "HTTP/1.0" && version != "HTTP/1.1") {
		return Request{}, false
	}
	return Request{Method: method, Target: target}, true
}

// Resolve returns the path of the file that answers a target, or false if there
// isn't one.
//
//   - whatever comes after "?" is ignored;
//   - a target that ends in "/" means the index.html of that folder;
//   - the result is always a file inside root, even with ".." or symbolic links
//     on the way.
func Resolve(root, target string) (string, bool) {
	target, _, _ = strings.Cut(target, "?")
	if strings.HasSuffix(target, "/") {
		target += "index.html"
	}
	// EvalSymlinks gives the real paths, so the comparison can't be fooled.
	root, err := filepath.EvalSymlinks(root)
	if err != nil {
		return "", false
	}
	path, err := filepath.EvalSymlinks(filepath.Join(root, target))
	if err != nil {
		return "", false
	}
	relative, err := filepath.Rel(root, path)
	if err != nil || !filepath.IsLocal(relative) {
		return "", false
	}
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		return "", false
	}
	return path, true
}

// ContentType chooses the type by the extension: html, css, js and txt give
// text/html, text/css, text/javascript and text/plain, all of them followed by
// "; charset=utf-8". png and svg give image/png and image/svg+xml. Any other is
// application/octet-stream.
func ContentType(path string) string {
	switch filepath.Ext(path) {
	case ".html":
		return "text/html; charset=utf-8"
	case ".css":
		return "text/css; charset=utf-8"
	case ".js":
		return "text/javascript; charset=utf-8"
	case ".txt":
		return "text/plain; charset=utf-8"
	case ".png":
		return "image/png"
	case ".svg":
		return "image/svg+xml"
	default:
		return "application/octet-stream"
	}
}
