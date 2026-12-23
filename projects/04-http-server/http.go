package main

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
	// TODO: write your solution.
	return Request{}, false
}

// Resolve returns the path of the file that answers a target, or false if there
// isn't one.
//
//   - whatever comes after "?" is ignored;
//   - a target that ends in "/" means the index.html of that folder;
//   - the result is always a file inside root, even with ".." or symbolic links
//     on the way.
func Resolve(root, target string) (string, bool) {
	// TODO: write your solution.
	return "", false
}

// ContentType chooses the type by the extension: html, css, js and txt give
// text/html, text/css, text/javascript and text/plain, all of them followed by
// "; charset=utf-8". png and svg give image/png and image/svg+xml. Any other is
// application/octet-stream.
func ContentType(path string) string {
	// TODO: write your solution.
	return ""
}
