package golangconcurrencyparallel

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

func TestTimer(t *testing.T) {
	timer := time.NewTimer(5 * time.Second)
	fmt.Println("Timer started", time.Now())

	time := <-timer.C
	fmt.Println("Timer finished", time)
}

func TestAfter(t *testing.T) {
	channel := time.After(5 * time.Second)
	fmt.Println("Timer started", time.Now())

	time := <-channel
	fmt.Println("Timer finished", time)
}

func TestAfterFunc(t *testing.T) {
	group := &sync.WaitGroup{}
	group.Add(1)

	time.AfterFunc(5 * time.Second, func() {
		fmt.Println("Timer finished", time.Now())
		group.Done()
	})

	group.Wait()
	fmt.Println("Timer started", time.Now())
}