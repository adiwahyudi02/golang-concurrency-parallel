package golangconcurrencyparallel

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

/*
	WaitGroup

	A WaitGroup is a synchronization primitive in Go that can be used to wait for multiple goroutines to finish executing.
	This is often needed when you want to run several tasks concurrently using goroutines but still need to ensure
	that all of them complete before the program continues or exits.

	To indicate that a new goroutine has been started, you use the Add(int) method (usually with 1 for each goroutine).
	When a goroutine finishes, it should call Done() to signal its completion.
	To block the main program until all goroutines have finished, you use the Wait() method.

	⚠️ Important Notes:
	The number you pass into Add() must match the number of goroutines that will call Done(). Otherwise, your program may deadlock or exit too early.
	Always call Add() before starting the goroutine, not inside it, to avoid race conditions.
	A WaitGroup should not be copied after first use; it should always be passed by reference (e.g., as a pointer).
*/

func RunAsync(group *sync.WaitGroup) {
	defer group.Done()
	group.Add(1)

	fmt.Println("Hello")
	time.Sleep(1 * time.Second)
}

func TestWaitGroup(t *testing.T) {
	group := &sync.WaitGroup{}

	for range 100 {
		go RunAsync(group)
	}

	group.Wait()
	fmt.Println("Finished")
}