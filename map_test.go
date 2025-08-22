package golangconcurrencyparallel

import (
	"fmt"
	"sync"
	"testing"
)

/*
	sync.Map in Go

	- Go provides a special struct called sync.Map.
	- Unlike a regular Go map, sync.Map is safe for concurrent use
		across multiple goroutines.
	- This makes it very useful when multiple goroutines need to
		read and write to the same map at the same time.

	Functions in sync.Map:
	- Store(key, value) → saves data into the map
	- Load(key) → retrieves data by key
	- Delete(key) → removes data by key
	- Range(func(key, value)) → iterates over all key-value pairs

	Use Case:
	- When you need a map that can be safely accessed
		by many goroutines without worrying about race conditions.
*/

func AddToMap(data *sync.Map, value int, group *sync.WaitGroup) {
	defer group.Done()
	group.Add(1)
	data.Store(value, value)
}

func TestMap(t *testing.T) {
	data := &sync.Map{}
	group := &sync.WaitGroup{}

	for i := range 100 {
		go AddToMap(data, i, group)
	}

	group.Wait()
	data.Range(func(key, value any) bool {
		fmt.Println(key, ":", value)
		return true
	})
}