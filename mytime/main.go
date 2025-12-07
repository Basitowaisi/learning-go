package main

import (
	"fmt"
	"time"
)

func main() {
	timeNow := time.Now()
	// fmt.Print(timeNow)
	fmt.Println(timeNow.Format("01-02-2006 15:04:05 Monday"))

	createdDate := time.Date(2020, time.August, 12, 02, 32, 0, 0, time.UTC)
	fmt.Println(createdDate)
	fmt.Println(createdDate.Format("01-02-2006 15:04:05 Monday"))
}
