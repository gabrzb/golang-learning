package main

import (
	"errors"
	"fmt"
	"math"
)

type Rect struct {
	Width, Height float64
}

// Value receiver: the method gets a copy. Use it when the method only reads.
func (r Rect) Area() float64 {
	return r.Width * r.Height
}

// Pointer receiver: the method can change the original value.
func (r *Rect) Scale(factor float64) {
	r.Width *= factor
	r.Height *= factor
}

var ErrInsufficientFunds = errors.New("insufficient funds")

type Account struct {
	balance int // unexported: only methods in this package touch it
}

func (a *Account) Deposit(amount int) {
	a.balance += amount
}

func (a *Account) Withdraw(amount int) error {
	if amount > a.balance {
		return ErrInsufficientFunds
	}
	a.balance -= amount
	return nil
}

func (a *Account) Balance() int {
	return a.balance
}

// You can declare methods on any type defined in your package, not only structs.
type Celsius float64

func (c Celsius) Fahrenheit() float64 {
	return math.Round(float64(c)*9/5 + 32)
}

func main() {
	r := Rect{Width: 2, Height: 3}
	fmt.Println("area:", r.Area())

	// Go takes &r for you when calling a pointer method on an addressable value.
	r.Scale(2)
	fmt.Println("scaled:", r, "area:", r.Area())

	var acc Account
	acc.Deposit(100)
	if err := acc.Withdraw(150); err != nil {
		fmt.Println("withdraw failed:", err)
	}
	fmt.Println("balance:", acc.Balance())

	fmt.Println("30°C =", Celsius(30).Fahrenheit(), "°F")

	// A method value binds the receiver. You can call it later like a function.
	area := r.Area
	fmt.Println("method value:", area())
}
