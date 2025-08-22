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

func DisplayNumber(number int) {
	fmt.Println(number)
}

func TestCreateManyGoroutine(t *testing.T) {
	for i := range 100000 {
		go DisplayNumber(i)
	}

	time.Sleep(5 * time.Second)
}