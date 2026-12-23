// Package basics has the exercises of stage 2.
package basics

import "strconv"

// Exercise 1: convert Celsius to Fahrenheit (multiply by 9/5 and add 32).
func ToFahrenheit(celsius float64) float64 {
	return celsius*9/5 + 32
}

// Exercise 2: return the average of the numbers, or 0 when there are none.
func Average(nums ...int) float64 {
	if len(nums) == 0 {
		return 0
	}
	total := 0
	for _, n := range nums {
		total += n
	}
	return float64(total) / float64(len(nums))
}

// Exercise 3: a leap year is divisible by 4, except centuries, which must be
// divisible by 400.
func IsLeapYear(year int) bool {
	return year%4 == 0 && (year%100 != 0 || year%400 == 0)
}

// Exercise 4: return "Fizz" for multiples of 3, "Buzz" for multiples of 5,
// "FizzBuzz" for multiples of both, and the number itself for the rest.
func FizzBuzz(n int) string {
	switch {
	case n%15 == 0:
		return "FizzBuzz"
	case n%3 == 0:
		return "Fizz"
	case n%5 == 0:
		return "Buzz"
	default:
		return strconv.Itoa(n)
	}
}

// Exercise 5: return a function that adds its argument to a running total and
// returns the total. Each accumulator has its own total.
func Accumulator() func(int) int {
	total := 0
	return func(n int) int {
		total += n
		return total
	}
}
