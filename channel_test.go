package golangconcurrencyparallel

import (
	"fmt"
	"strconv"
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


func TestRangeChannel(t *testing.T) {
	channel := make(chan string)

	go func() {
		for i := range 10 {
			channel <- "Hello " + strconv.Itoa(i)
		}

		close(channel)
	}()

	for msg := range channel {
		fmt.Println(msg)
	}
}


func TestSelectChannel(t *testing.T) {
	channel1 := make(chan string)
	channel2 := make(chan string)

	defer close(channel1)
	defer close(channel2)

	go GiveMeResponse(channel1)
	go GiveMeResponse(channel2)

	counter := 0
	for {	
		select {
		case msg1 := <-channel1:
			fmt.Println("From channel 1: " + msg1)
			counter++
		case msg2 := <-channel2:
			fmt.Println("From channel 2: " + msg2)
			counter++
		}

		if counter == 2 {
			break
		}
	}
}

func TestDefaultSelectChannel(t *testing.T) {
	channel1 := make(chan string)
	channel2 := make(chan string)

	defer close(channel1)
	defer close(channel2)

	go GiveMeResponse(channel1)
	go GiveMeResponse(channel2)

	counter := 0
	for {	
		select {
		case msg1 := <-channel1:
			fmt.Println("From channel 1: " + msg1)
			counter++
		case msg2 := <-channel2:
			fmt.Println("From channel 2: " + msg2)
			counter++
		default:
			fmt.Println("Waiting message...")
		}

		if counter == 2 {
			break
		}
	}
}