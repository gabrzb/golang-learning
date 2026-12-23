package main

import "testing"

func TestParallelSum(t *testing.T) {
	nums := make([]int, 101)
	for i := range nums {
		nums[i] = i
	}
	for _, workers := range []int{1, 3, 8, 200} {
		if got := parallelSum(nums, workers); got != 5050 {
			t.Errorf("parallelSum with %d workers = %d; want 5050", workers, got)
		}
	}
}
