package main

import (
	"fmt"
	"time"
)

func main() {
	// select waits on several channel operations and runs the first one ready.
	fast := make(chan string)
	slow := make(chan string)
	go func() { time.Sleep(50 * time.Millisecond); slow <- "slow" }()
	go func() { time.Sleep(10 * time.Millisecond); fast <- "fast" }()

	for range 2 {
		select {
		case msg := <-fast:
			fmt.Println("got", msg)
		case msg := <-slow:
			fmt.Println("got", msg)
		}
	}

	// Timeout: time.After returns a channel that fires once after the duration.
	result := make(chan string, 1)
	go func() { time.Sleep(200 * time.Millisecond); result <- "late" }()
	select {
	case r := <-result:
		fmt.Println(r)
	case <-time.After(50 * time.Millisecond):
		fmt.Println("timed out")
	}

	// default makes select non-blocking.
	queue := make(chan int, 1)
	for i := range 3 {
		select {
		case queue <- i:
			fmt.Println("queued", i)
		default:
			fmt.Println("queue full, dropped", i)
		}
	}

	// A for-select loop with a ticker and a stop signal.
	ticker := time.NewTicker(20 * time.Millisecond)
	defer ticker.Stop()
	stop := time.After(70 * time.Millisecond)
	for {
		select {
		case t := <-ticker.C:
			fmt.Println("tick", t.Format("15:04:05.000"))
		case <-stop:
			fmt.Println("stopped")
			return
		}
	}
}
