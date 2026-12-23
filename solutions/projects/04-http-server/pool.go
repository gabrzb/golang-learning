package main

import (
	"log"
	"sync"
)

// Pool is a fixed group of goroutines that run jobs from a queue.
type Pool struct {
	jobs    chan func()
	workers sync.WaitGroup
}

// NewPool starts size goroutines. It panics if size is less than 1.
func NewPool(size int) *Pool {
	if size < 1 {
		panic("a pool needs at least one goroutine")
	}
	p := &Pool{jobs: make(chan func(), 64)}
	for range size {
		p.workers.Go(func() {
			for job := range p.jobs {
				runJob(job)
			}
		})
	}
	return p
}

// runJob is a separate function so that the recover ends one job, not the loop.
func runJob(job func()) {
	defer func() {
		if r := recover(); r != nil {
			log.Println("a job panicked:", r)
		}
	}()
	job()
}

// Execute puts a job in the queue. If the queue is full, it waits for a place.
// A job that panics doesn't take a goroutine away from the pool.
func (p *Pool) Execute(job func()) {
	p.jobs <- job
}

// Close waits for all the jobs already accepted. Execute can't be called after
// it.
func (p *Pool) Close() {
	close(p.jobs)
	p.workers.Wait()
}
