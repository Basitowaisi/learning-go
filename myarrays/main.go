package main

import "fmt"

func main() {
	var fruitList [4]string

	fruitList[0] = "apple"
	fruitList[1] = "tomato"
	// fruitList[2] = "puny"
	fruitList[3] = "banana"

	fmt.Println(fruitList)
	fmt.Println(len(fruitList))

	var vegList = [5]string{"potato", "beans", "mushroom"}
	fmt.Println(vegList)
	fmt.Println(len(vegList))

}
