package golangconcurrencyparallel

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

/*
   Mutex (Mutual Exclusion)

   In Go, when multiple goroutines try to access or modify
   the same data at the same time, a race condition may occur.

   To prevent this, we use sync.Mutex.
   - When a goroutine calls mutex.Lock(),
     only that goroutine can enter and access
     the critical section (code sensitive to race conditions).
   - Other goroutines that try to Lock() will be forced
     to wait until the mutex is Unlocked() by the previous goroutine.
   - This ensures that only one goroutine can modify
     the shared data at a time, preventing race conditions.
*/

func TestMutex(t *testing.T) {
	x := 0
	var mutex sync.Mutex

	for range 1000 {
		go func() {
			mutex.Lock()
			for range 100 {
				x++
			}
			mutex.Unlock()
		}()
	}

	time.Sleep(5 * time.Second)

	// this final value will be 100000
	fmt.Println("Counter:", x)
}