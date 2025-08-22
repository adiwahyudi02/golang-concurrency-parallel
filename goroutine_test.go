package golangconcurrencyparallel

import (
	"fmt"
	"testing"
	"time"
)


func Hello() {
	fmt.Println("Hello")
}

func TestCreateGoroutine(t *testing.T) {
	go Hello()
	fmt.Println("Hi")

	time.Sleep(1 * time.Second)
}