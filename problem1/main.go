package main

import (
	"fmt"
	"sync"
)

// Solution 1: Using sync.Map
func withSyncMap() {
	var sm sync.Map
	var wg sync.WaitGroup

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(key int) {
			defer wg.Done()
			sm.Store("key", key)
		}(i)
	}

	wg.Wait()

	value, _ := sm.Load("key")
	fmt.Printf("[sync.Map] Value: %d\n", value)
}

// Solution 2: Using sync.RWMutex with a regular map
func withRWMutex() {
	safeMap := make(map[string]int)
	var mu sync.RWMutex
	var wg sync.WaitGroup

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(key int) {
			defer wg.Done()
			mu.Lock()
			safeMap["key"] = key
			mu.Unlock()
		}(i)
	}

	wg.Wait()

	mu.RLock()
	value := safeMap["key"]
	mu.RUnlock()

	fmt.Printf("[sync.RWMutex] Value: %d\n", value)
}

func main() {
	withSyncMap()
	withRWMutex()
}
