package golangconcurrencyparallel

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

/*
	Deadlock

	Be careful when building parallel or concurrent applications,
	one common problem we often face is Deadlock.

	Deadlock is a condition where goroutines wait for each other’s lock,
	so none of them can continue execution.

	Deadlock simulation example:
	- Goroutine 1 locks user mutex 1, then tries to lock user mutex 2
	- Goroutine 2 locks user mutex 2, then tries to lock user mutex 1
	- Both keep waiting for each other, so neither can proceed
*/


type UserBalance struct {
	sync.Mutex
	Name string
	Balance int
}

func (user *UserBalance) Lock() {
	user.Mutex.Lock()
}

func (user *UserBalance) Unlock() {
	user.Mutex.Unlock()
}

func (user *UserBalance) Change(amount int) {
	user.Balance += amount
}

func Transfer(user1, user2 *UserBalance, amount int) {
	user1.Lock()
	fmt.Println("Lock user 1", user1.Name)
	user1.Change(-amount)

	time.Sleep(1 * time.Second)

	user2.Lock()
	fmt.Println("Lock user 2", user2.Name)
	user2.Change(amount)

	time.Sleep(1 * time.Second)

	user1.Unlock()
	user2.Unlock()
}

func TestDeadlock(t *testing.T) {
	user1 := UserBalance{Name: "John", Balance: 1000000}
	user2 := UserBalance{Name: "Doe", Balance: 1000000}

	go Transfer(&user1, &user2, 100000)

	// this will cause deadlock
	go Transfer(&user2, &user1, 200000)


	// this will kill the deadlock timeout
	time.Sleep(2 * time.Second)

	fmt.Println("User 1:", user1.Name, "Balance:", user1.Balance)
	fmt.Println("User 2:", user2.Name, "Balance:", user2.Balance)

	// output
	// Lock user 1 Doe
	// Lock user 1 John
	// User 1: John Balance: 900000
	// User 2: Doe Balance: 800000

	// If you can see the output above, we only lock the user1
	// the second goroutine will not be able to lock user2
	// because the first goroutine has already locked user1
}