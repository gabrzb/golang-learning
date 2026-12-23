package observing

import (
	"bytes"
	"encoding/json"
	"testing"
	"time"
	_ "time/tzdata" // the time zones, for systems that don't have them
)

func TestEx1NewLogger(t *testing.T) {
	var out bytes.Buffer
	logger := NewLogger(&out)
	logger.Debug("not shown")
	logger.Info("login", "user", "ana", "password", "1234")

	var entry map[string]any
	if err := json.Unmarshal(out.Bytes(), &entry); err != nil {
		t.Fatalf("want one line of JSON, got %q: %v", out.String(), err)
	}
	for key, want := range map[string]string{"msg": "login", "user": "ana", "password": "[hidden]"} {
		if entry[key] != want {
			t.Errorf("%s = %v; want %q", key, entry[key], want)
		}
	}
}

func location(t *testing.T, name string) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation(name)
	if err != nil {
		t.Fatal(err)
	}
	return loc
}

func TestEx2ParseDate(t *testing.T) {
	got, err := ParseDate("25/12/2026 18:30", location(t, "America/Sao_Paulo"))
	want := time.Date(2026, time.December, 25, 21, 30, 0, 0, time.UTC)
	if err != nil || !got.Equal(want) {
		t.Errorf("ParseDate = %v, %v; want %v, nil", got, err, want)
	}
	if _, err := ParseDate("2026-12-25", time.UTC); err == nil {
		t.Error("a date in another format gave no error")
	}
}

func TestEx3DaysBetween(t *testing.T) {
	// On March 8, 2026, New York skips one hour.
	newYork := location(t, "America/New_York")
	date := func(day, hour int) time.Time {
		return time.Date(2026, time.March, day, hour, 0, 0, 0, newYork)
	}
	tests := []struct {
		a, b time.Time
		want int
	}{
		{date(1, 23), date(2, 1), 1},
		{date(1, 0), date(1, 23), 0},
		{date(8, 0), date(9, 0), 1},
		{date(9, 0), date(7, 0), -2},
	}
	for _, tt := range tests {
		if got := DaysBetween(tt.a, tt.b); got != tt.want {
			t.Errorf("DaysBetween(%v, %v) = %d; want %d", tt.a, tt.b, got, tt.want)
		}
	}
}
