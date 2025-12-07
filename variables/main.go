package main

import "fmt"

func main() {
	var name string = "Basit"
	fmt.Println("Hello, World!", name)
	fmt.Printf("Var is of Type %T \n", name)

	var age uint = 255
	fmt.Printf("Var is of Type %T \n", age)

	var isLoggedIn bool = true
	fmt.Printf("Var is of Type %T \n", isLoggedIn)

	var floatNum float64 = 42.23213213123231231132312132
	fmt.Println("Hello, World!", floatNum)
	fmt.Printf("Var is of Type %T \n", floatNum)

	floatNum2 := 532.325233523

	fmt.Printf("Var with value %f of Type %T \n", floatNum2, floatNum2)

}
