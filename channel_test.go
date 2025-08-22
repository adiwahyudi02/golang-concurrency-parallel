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

func GiveMeResponse(channel chan string) {
	time.Sleep(2 * time.Second)
	channel <- "Hello"
}

func TestChannelAsParameter(t *testing.T) {
	channel := make(chan string)
	defer close(channel)

	go GiveMeResponse(channel)

	msg := <-channel
	fmt.Println(msg)

	time.Sleep(5 * time.Second)
}


func OnlyIn(channel chan<- string) {
	time.Sleep(2 * time.Second)
	channel <- "Hello"
}

func OnlyOut(channel <-chan string) {
	msg := <-channel
	fmt.Println(msg)
}

func TestInOutChannel(t *testing.T) {
	channel := make(chan string)
	defer close(channel)

	go OnlyIn(channel)
	go OnlyOut(channel)

	time.Sleep(5 * time.Second)
}


func TestBufferedChannel(t *testing.T) {
	channel := make(chan string, 3)
	defer close(channel)

	go func() {
		channel <- "Hello"
		channel <- "Assalamualaikum"
		channel <- "Olla"
	}()

	go func() {
		fmt.Println(<-channel)
		fmt.Println(<-channel)
		fmt.Println(<-channel)
	}()

	time.Sleep(2 * time.Second)
	fmt.Println("Finished")
}