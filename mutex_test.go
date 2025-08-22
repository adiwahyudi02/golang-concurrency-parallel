package golangconcurrencyparallel

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

/*
   Mutex (Mutual Exclusion)

   In Go, when multiple goroutines try to access or modify
   the same data at the same time, a race condition may occur.

   To prevent this, we use sync.Mutex.
   - When a goroutine calls mutex.Lock(),
     only that goroutine can enter and access
     the critical section (code sensitive to race conditions).
   - Other goroutines that try to Lock() will be forced
     to wait until the mutex is Unlocked() by the previous goroutine.
   - This ensures that only one goroutine can modify
     the shared data at a time, preventing race conditions.
*/

func TestMutex(t *testing.T) {
	x := 0
	var mutex sync.Mutex

	for range 1000 {
		go func() {
			mutex.Lock()
			for range 100 {
				x++
			}
			mutex.Unlock()
		}()
	}

	time.Sleep(5 * time.Second)

	// this final value will be 100000
	fmt.Println("Counter:", x)
}


/*
	RWMutex (Read Write Mutex)

	Sometimes, we need to apply locking not only when modifying data,
	but also when reading data.

	We could use a regular Mutex, but the issue is that both read and write
	operations would compete with each other.

	Go provides a struct called RWMutex (Read Write Mutex) to handle this.
	This type of Mutex has two kinds of locks:
	- A lock for reading (RLock)
	- A lock for writing (Lock)

	The benefit is that multiple goroutines can safely read data at the same time
	using RLock, but only one goroutine can hold the write lock (Lock).
*/


type BankAccount struct {
	RWMutex sync.RWMutex
	Balance int
}

func (account *BankAccount) AddBalance(amount int) {
	account.RWMutex.Lock()
	account.Balance += amount
	account.RWMutex.Unlock()
}

func (account *BankAccount) GetBalance() int {
	account.RWMutex.RLock()
	balance := account.Balance
	account.RWMutex.RUnlock()
	return balance
}

func TestRWMutex(t *testing.T) {
	account := BankAccount{}

	for range 100 {
		go func() {
			for range 100 {
				account.AddBalance(1)
				fmt.Println(account.GetBalance())
			}
		}()
	}

	time.Sleep(5 * time.Second)
	fmt.Println("Total balance:", account.GetBalance())
}