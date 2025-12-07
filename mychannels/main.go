package main

import (
	"fmt"
	"sync"
)

func main() {
	fmt.Println("Channels in golang")
	myCh := make(chan int, 2) //buffer channel

	// myCh <- 5
	// fmt.Println(<-myCh)

	wg := &sync.WaitGroup{}

	wg.Add(2)

	go func(ch <-chan int, wg *sync.WaitGroup) { //receive only

		defer wg.Done()
		val, IsChannelOpen := <-myCh
		fmt.Println(IsChannelOpen, val)

	}(myCh, wg)
	go func(ch chan<- int, wg *sync.WaitGroup) { //send only
		myCh <- 0
		close(myCh)
		defer wg.Done()
		// myCh <- 121
		// myCh <- 50

	}(myCh, wg)
	wg.Wait()

}
