package main

import "fmt"

func main() {
	// var ptr *int

	// fmt.Println("Value of ptr is, ", ptr)
	myNumber := 23

	var ptr = &myNumber

	fmt.Println("Value of ptr is", *ptr)

	*ptr = *ptr * 2

	fmt.Println("new value of ptr is", myNumber)
}
