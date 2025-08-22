package golangconcurrencyparallel

import (
	"fmt"
	"sync"
	"testing"
)

/*
	Once

	A feature in Go used to make sure a function is executed only once.
	No matter how many goroutines try to call it, only the first one will run the function.
	The other goroutines will be ignored, meaning the function will not run again.
*/


var counter = 0

func Increment() {
	counter++
}

func TestOnce(t *testing.T) {
	once := sync.Once{}
	group := &sync.WaitGroup{}

	for range 100 {
		go func() {
			group.Add(1)
			once.Do(Increment)
			group.Done()
		}()
	}

	group.Wait()
	fmt.Println("Counter:", counter)
}