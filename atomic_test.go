package golangconcurrencyparallel

import (
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
)

/*
Atomic in Go

The sync/atomic package provides low-level atomic memory primitives
that allow safe concurrent access to shared variables without using Mutex.
It ensures operations are performed atomically (indivisible),
so multiple goroutines can read/write safely.

Doc: https://golang.org/pkg/sync/atomic/

Use Cases:
- Counters that are updated by many goroutines.
- Implementing lock-free algorithms.
- When you need high performance and minimal locking.

⚠️ Notes:
- Works only with primitive types (int32, int64, uint32, etc.).
- For complex data structures, use Mutex or other synchronization.
*/



func TestAtomic(t *testing.T) {
	var x int64 = 0
	group := &sync.WaitGroup{}

	for range 1000 {
		go func() {
			group.Add(1)
			defer group.Done()
			for range 100 {
				// if we use normal variable, it will raise a race condition
				// x++

				// this will be safe from the race condition
				atomic.AddInt64(&x, 1)
			}
		}()
	}

	group.Wait()
	fmt.Println("Counter:", x)
}