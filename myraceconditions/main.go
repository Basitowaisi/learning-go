package main

import (
	"fmt"
	"sync"
)

func main() {

	wg := &sync.WaitGroup{}
	// mut := &sync.Mutex{}
	mut := &sync.RWMutex{}

	var score = []int{0}

	go func(wg *sync.WaitGroup, mut *sync.RWMutex) {
		defer wg.Done()
		mut.Lock()
		fmt.Println("Running 1")
		score = append(score, 1)
		mut.Unlock()
	}(wg, mut)

	wg.Add(1)

	go func(wg *sync.WaitGroup, mut *sync.RWMutex) {
		defer wg.Done()
		mut.Lock()
		fmt.Println("Running 2")
		score = append(score, 2)
		mut.Unlock()
	}(wg, mut)
	wg.Add(1)

	go func(wg *sync.WaitGroup, mut *sync.RWMutex) {
		defer wg.Done()
		mut.Lock()
		fmt.Println("Running 3")
		score = append(score, 3)
		mut.Unlock()
	}(wg, mut)
	wg.Add(1)

	go func(wg *sync.WaitGroup, mut *sync.RWMutex) {
		defer wg.Done()
		fmt.Println("Running 4")
		mut.RLock()
		fmt.Println(score)
		mut.RUnlock()
	}(wg, mut)
	wg.Add(1)

	wg.Wait()

}
