package golangconcurrencyparallel

import (
	"fmt"
	"testing"
	"time"
)

/*
	⚠️ Issues with Goroutines

	When we use goroutines, they don’t just run concurrently, but can also run in parallel
	since multiple threads may execute simultaneously.
	This becomes dangerous when multiple goroutines try to read and write to the same variable at the same time.
	Such a situation can cause a Race Condition, where the program’s output becomes unpredictable
	because the final result depends on the timing of goroutine execution.
*/

func TestRaceCondition(t *testing.T) {
	x := 0

	for range 1000 {
		go func() {
			for range 100 {
				x++
			}
		}()
	}

	time.Sleep(5 * time.Second)

	// this final value won't be 100000 and unpredictable
	fmt.Println("Counter:", x)
}