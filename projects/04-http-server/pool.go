package main

// Pool is a fixed group of goroutines that run jobs from a queue.
type Pool struct {
	// Choose the fields.
}

// NewPool starts size goroutines. It panics if size is less than 1.
func NewPool(size int) *Pool {
	// TODO: write your solution.
	return &Pool{}
}

// Execute puts a job in the queue. If the queue is full, it waits for a place.
// A job that panics doesn't take a goroutine away from the pool.
func (p *Pool) Execute(job func()) {
	// TODO: write your solution.
}

// Close waits for all the jobs already accepted. Execute can't be called after
// it.
func (p *Pool) Close() {
	// TODO: write your solution.
}
