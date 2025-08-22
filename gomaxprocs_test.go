package golangconcurrencyparallel

import (
	"fmt"
	"runtime"
	"sync"
	"testing"
	"time"
)

func TestGetGomaxprocs(t *testing.T) {
	group := &sync.WaitGroup{}

	// This will create 100 goroutines
	for range 100 {
		group.Add(1)
		go func () {
			time.Sleep(3 * time.Second)
			group.Done()
		}()
	}

	totalCPUs := runtime.NumCPU()
	fmt.Println("Number of CPUs:", totalCPUs)

	totalThreads := runtime.GOMAXPROCS(-1)
	fmt.Println("Number of threads:", totalThreads)

	totalGoroutines := runtime.NumGoroutine()
	fmt.Println("Number of goroutines:", totalGoroutines)	

	group.Wait()
}


func TestChangeThreadNumber(t *testing.T) {
	fmt.Println("Number of threads before:", runtime.GOMAXPROCS(-1))

	runtime.GOMAXPROCS(20)
	fmt.Println("Number of threads after:", runtime.GOMAXPROCS(-1))

}