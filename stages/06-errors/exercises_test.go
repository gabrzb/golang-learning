package failures

import (
	"errors"
	"strconv"
	"strings"
	"testing"
)

func TestEx1ParsePort(t *testing.T) {
	if got, err := ParsePort("8080"); got != 8080 || err != nil {
		t.Errorf("ParsePort(\"8080\") = %d, %v; want 8080, nil", got, err)
	}
	for _, text := range []string{"0", "-1", "65536"} {
		if _, err := ParsePort(text); !errors.Is(err, ErrOutOfRange) {
			t.Errorf("ParsePort(%q) error = %v; want ErrOutOfRange", text, err)
		}
	}
	if _, err := ParsePort("http"); !errors.Is(err, strconv.ErrSyntax) {
		t.Errorf("ParsePort(\"http\") error = %v; want strconv.ErrSyntax inside", err)
	}
}

func TestEx2LineError(t *testing.T) {
	err := &LineError{Line: 3, Err: ErrOutOfRange}
	if got := err.Error(); got != "line 3: out of range" {
		t.Errorf("Error() = %q; want %q", got, "line 3: out of range")
	}
	if !errors.Is(err, ErrOutOfRange) {
		t.Error("errors.Is does not find the wrapped error")
	}
}

func TestEx3SumLines(t *testing.T) {
	for text, want := range map[string]int{"": 0, "1\n2\n3\n": 6, "10\n-4": 6} {
		if got, err := SumLines(text); got != want || err != nil {
			t.Errorf("SumLines(%q) = %d, %v; want %d, nil", text, got, err, want)
		}
	}
	_, err := SumLines("1\nx\n3")
	lineErr, ok := errors.AsType[*LineError](err)
	if !ok {
		t.Fatalf("error = %v; want a *LineError", err)
	}
	if lineErr.Line != 2 {
		t.Errorf("Line = %d; want 2", lineErr.Line)
	}
}

func TestEx4Safely(t *testing.T) {
	ran := false
	if err := Safely(func() { ran = true }); err != nil || !ran {
		t.Errorf("without a panic: err = %v, ran = %v; want nil, true", err, ran)
	}
	err := Safely(func() { panic("no fuel") })
	if err == nil || !strings.Contains(err.Error(), "no fuel") {
		t.Errorf("err = %v; want one that mentions \"no fuel\"", err)
	}
}
