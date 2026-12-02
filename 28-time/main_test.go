package main

import (
	"testing"
	"time"
)

func date(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func TestAge(t *testing.T) {
	birth := date(2000, time.March, 10)
	tests := []struct {
		name  string
		birth time.Time
		now   time.Time
		want  int
	}{
		{"day before birthday", birth, date(2024, time.March, 9), 23},
		{"on birthday", birth, date(2024, time.March, 10), 24},
		{"earlier month", birth, date(2024, time.January, 31), 23},
		{"later month", birth, date(2024, time.December, 1), 24},
		{"newborn", birth, birth, 0},
		{"leap day, non-leap year Feb 28", date(2000, time.February, 29), date(2023, time.February, 28), 22},
		{"leap day, non-leap year Mar 1", date(2000, time.February, 29), date(2023, time.March, 1), 23},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Age(tt.birth, tt.now); got != tt.want {
				t.Errorf("Age = %d; want %d", got, tt.want)
			}
		})
	}
}

func TestFormatRoundTrip(t *testing.T) {
	const layout = "02/01/2006 15:04"
	in := "09/03/2024 14:05"
	parsed, err := time.Parse(layout, in)
	if err != nil {
		t.Fatal(err)
	}
	if out := parsed.Format(layout); out != in {
		t.Errorf("round trip = %q; want %q", out, in)
	}
}
