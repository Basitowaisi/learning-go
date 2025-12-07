package main

import (
	"fmt"
	"sort"
)

func main() {
	var fruitList = []string{"Apple", "Tomato", "Peach"}
	fmt.Printf("Type of fruitlist is %T\n", fruitList)
	fruitList = append(fruitList, "Banana", "Mango")
	fmt.Println(fruitList)
	fruitList = append(fruitList[1:])
	// fruitList = append(fruitList[1:3])
	// fruitList = append(fruitList[:3])
	fmt.Println(fruitList)

	highScores := make([]int, 4)
	highScores[0] = 234
	highScores[1] = 2 * 234
	highScores[2] = 3 * 234
	highScores[3] = 4 * 234
	// highScores[4] = 5 * 234

	highScores = append(highScores, 555, 666, 777)

	fmt.Println(highScores)

	fmt.Println(sort.IntsAreSorted(highScores))

	sort.Ints(highScores)

	fmt.Println(highScores)

	fmt.Println(sort.IntsAreSorted(highScores))

	// remove value from slice based on index

	var courses = []string{"React", "Javascript", "Swift", "Python", "Ruby"}
	fmt.Println(courses)
	var index int = 2

	courses = append(courses[:index], courses[index+1:]...)
	fmt.Println(courses)

}
