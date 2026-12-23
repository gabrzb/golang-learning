package files

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/iotest"
)

var errBroken = errors.New("broken reader")

func TestEx1CountWords(t *testing.T) {
	if got, err := CountWords(strings.NewReader("go is\n  fun ")); got != 3 || err != nil {
		t.Errorf("CountWords = %d, %v; want 3, nil", got, err)
	}
	if _, err := CountWords(iotest.ErrReader(errBroken)); !errors.Is(err, errBroken) {
		t.Errorf("error = %v; want the error of the reader", err)
	}
}

func TestEx2NumberLines(t *testing.T) {
	var out strings.Builder
	if err := NumberLines(&out, strings.NewReader("first\n\nlast")); err != nil {
		t.Fatal(err)
	}
	if want := "1: first\n2: \n3: last\n"; out.String() != want {
		t.Errorf("output = %q; want %q", out.String(), want)
	}
}

func TestEx3SaveLines(t *testing.T) {
	path := filepath.Join(t.TempDir(), "lines.txt")
	for _, lines := range [][]string{{"a", "b", "c"}, {"d"}} {
		if err := SaveLines(path, lines); err != nil {
			t.Fatal(err)
		}
		got, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if want := strings.Join(lines, "\n") + "\n"; string(got) != want {
			t.Errorf("file = %q; want %q", got, want)
		}
	}
	if err := SaveLines(t.TempDir(), nil); err == nil {
		t.Error("writing over a folder gave no error")
	}
}

func TestEx4Config(t *testing.T) {
	got, err := DecodeConfig([]byte(`{"host": "localhost", "debug": true}`))
	if want := (Config{Host: "localhost", Port: 8080, Debug: true}); got != want || err != nil {
		t.Errorf("DecodeConfig = %+v, %v; want %+v, nil", got, err, want)
	}
	for _, invalid := range []string{`{"hots": "typo"}`, `{`} {
		if _, err := DecodeConfig([]byte(invalid)); err == nil {
			t.Errorf("DecodeConfig(%s) gave no error", invalid)
		}
	}
	data, _ := json.Marshal(Config{Host: "a", Port: 1})
	if want := `{"host":"a","port":1}`; string(data) != want {
		t.Errorf("Marshal = %s; want %s", data, want)
	}
}
