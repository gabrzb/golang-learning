package basics

import "testing"

func TestEx1ToFahrenheit(t *testing.T) {
	for celsius, want := range map[float64]float64{0: 32, 100: 212, -40: -40, 37.5: 99.5} {
		if got := ToFahrenheit(celsius); got != want {
			t.Errorf("ToFahrenheit(%v) = %v; want %v", celsius, got, want)
		}
	}
}

func TestEx2Average(t *testing.T) {
	if got := Average(1, 2); got != 1.5 {
		t.Errorf("Average(1, 2) = %v; want 1.5", got)
	}
	if got := Average(); got != 0 {
		t.Errorf("Average() = %v; want 0", got)
	}
}

func TestEx3IsLeapYear(t *testing.T) {
	for year, want := range map[int]bool{2024: true, 2023: false, 1900: false, 2000: true} {
		if got := IsLeapYear(year); got != want {
			t.Errorf("IsLeapYear(%d) = %v; want %v", year, got, want)
		}
	}
}

func TestEx4FizzBuzz(t *testing.T) {
	for n, want := range map[int]string{1: "1", 9: "Fizz", 10: "Buzz", 30: "FizzBuzz"} {
		if got := FizzBuzz(n); got != want {
			t.Errorf("FizzBuzz(%d) = %q; want %q", n, got, want)
		}
	}
}

func TestEx5Accumulator(t *testing.T) {
	a, b := Accumulator(), Accumulator()
	if a == nil || b == nil {
		t.Fatal("Accumulator() = nil; want a function")
	}
	a(2)
	if got := a(3); got != 5 {
		t.Errorf("after adding 2 and 3, total = %d; want 5", got)
	}
	if got := b(1); got != 1 {
		t.Errorf("second accumulator = %d; want 1: the total is shared", got)
	}
}
