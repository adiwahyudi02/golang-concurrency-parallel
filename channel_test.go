package golangconcurrencyparallel

import (
	"fmt"
	"testing"
	"time"
)

func TestCreateChannel(t *testing.T) {
	channel := make(chan string)
	defer close(channel)

	go func() {
		time.Sleep(2 * time.Second)
		channel <- "Hello"

		fmt.Println("Finished greeting")
	}()

	msg := <-channel
	fmt.Println(msg)

	time.Sleep(5 * time.Second)
}
