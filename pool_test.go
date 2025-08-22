package golangconcurrencyparallel

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

func TestPool(t *testing.T) {
	pool := sync.Pool{}
	pool.Put("Pool 1")
	pool.Put("Pool 2")
	pool.Put("Pool 3")


	for range 10 {
		go func() {
			value := pool.Get()
			fmt.Println(value)
			pool.Put(value)
		}()
	}

	time.Sleep(3 * time.Second)
	fmt.Println("Finished")
}

func TestPoolWithDefault(t *testing.T) {
	pool := sync.Pool{
		New: func() any {
			return "Default Pool"
		},
	}

	pool.Put("Pool 1")
	pool.Put("Pool 2")
	pool.Put("Pool 3")


	for range 10 {
		go func() {
			value := pool.Get()
			fmt.Println(value)

			// let's say we don't put it back
			// pool.Put(value)
		}()
	}

	time.Sleep(3 * time.Second)
	fmt.Println("Finished")
}