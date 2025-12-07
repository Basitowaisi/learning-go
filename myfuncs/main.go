package main

import "fmt"

func main() {
	fmt.Println("Wel")
	sayHello()
	greeter2()

	result := add(1, 3)

	fmt.Println("Result", result)

	result2, message := proAdder(1, 2, 3, 4, 5, 6)

	fmt.Println(message, result2)

}

func add(a int, b int) int {
	return a + b
}

func proAdder(values ...int) (int, string) {
	total := 0
	for i := range values {
		total += values[i]
	}
	return total, "Hi Pro Adder"
}

func greeter2() {
	fmt.Println("Another Method")
}

func sayHello() {
	fmt.Println("Say Hello")
}
