package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

// Solution 1: Using sync.Mutex
func withMutex() {
	var counter int
	var mu sync.Mutex
	var wg sync.WaitGroup

	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			mu.Lock()
			counter++
			mu.Unlock()
		}()
	}

	wg.Wait()
	fmt.Println("[sync.Mutex] Counter:", counter)
}

// Solution 2: Using sync/atomic
func withAtomic() {
	var counter int64
	var wg sync.WaitGroup

	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			atomic.AddInt64(&counter, 1)
		}()
	}

	wg.Wait()
	fmt.Println("[sync/atomic] Counter:", atomic.LoadInt64(&counter))
}

func main() {
	withMutex()
	withAtomic()
}
