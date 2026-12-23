package greet

import "testing"

// Tests in the same package can reach unexported names like capitalize.
func TestCapitalize(t *testing.T) {
	tests := map[string]string{"": "", "go": "Go", "Go": "Go"}
	for in, want := range tests {
		if got := capitalize(in); got != want {
			t.Errorf("capitalize(%q) = %q; want %q", in, got, want)
		}
	}
}

func TestHello(t *testing.T) {
	if got := Hello("gopher"); got != "Hello, Gopher!" {
		t.Errorf("Hello = %q", got)
	}
}
