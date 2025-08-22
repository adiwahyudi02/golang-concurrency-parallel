package golangconcurrencyparallel

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

/*
Cond in Go

Cond (Condition Variable) is a synchronization primitive
that allows goroutines to wait until they are signaled.

- Cond always needs a Locker (Mutex or RWMutex) to work.
- Unlike a normal Locker, Cond has special methods:

  1. Wait()
     - Used by a goroutine to pause and wait for a condition.
     - While waiting, the goroutine releases the lock temporarily.
     - When woken up, it will re-acquire the lock before resuming.

  2. Signal()
     - Wakes up one waiting goroutine.
     - Useful if you only want to notify one goroutine to continue.

  3. Broadcast()
     - Wakes up all waiting goroutines at once.
     - Useful if multiple goroutines should be notified.

To create a Cond:
  cond := sync.NewCond(&sync.Mutex{})

Common use case:
- Goroutines wait for a certain condition (e.g., data available).
- Another goroutine signals (Signal or Broadcast) when the condition is met.
*/


var locker = sync.Mutex{}
var cond = sync.NewCond(&locker)
var group = &sync.WaitGroup{}

func Wait(i int) {
	group.Add(1)
	defer group.Done()

	cond.L.Lock()
	cond.Wait()
	fmt.Println("Done", i)
	cond.L.Unlock()
}

func TestCond(t *testing.T) {
	for i := range 10 {
		go Wait(i)
	}	

	// This will broadcast one every 1 second
	// go func(){
	// 	for range 10 {
	// 		time.Sleep(1 * time.Second)
	// 		cond.Signal()
	// 	}
	// }()

	// This will broadcast all after 1 second
	go func() {
		time.Sleep(1 * time.Second)
		cond.Broadcast()
	}()

	group.Wait()
}