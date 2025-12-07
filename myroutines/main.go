package main

import (
	"fmt"
	"net/http"
	"sync"
)

var signals = []string{"test"}

var wg sync.WaitGroup //pointer
var mut sync.Mutex    //pointer

func main() {
	// go greeter("Hello")
	// greeter("World")
	websiteList := []string{"https://go.dev", "https://google.com", "https://fb.com", "https://github.com"}

	for _, web := range websiteList {
		go GetStatusCode(web)
		wg.Add(1)
	}

	wg.Wait()
	fmt.Println(signals)

}

// func greeter(s string) {
// 	for i := 0; i < 5; i++ {
// 		time.Sleep(3 * time.Millisecond)
// 		fmt.Println(s)
// 	}
// }

func GetStatusCode(endpoint string) {

	defer wg.Done()

	response, err := http.Get(endpoint)
	if err != nil {
		fmt.Println("Oops in endpoint")
		return
	} else {
		mut.Lock()
		fmt.Printf("%d status code for %s\n", response.StatusCode, endpoint)
		signals = append(signals, endpoint)
		mut.Unlock()
	}

}
