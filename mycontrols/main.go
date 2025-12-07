package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {
	fmt.Println("Control Flow")
	loginCount := 10

	var result string

	if loginCount < 10 {
		result = "Regular User"
	} else if loginCount > 10 {
		result = "Watch out"
	} else {
		result = "Exactly 10 logins"
	}

	fmt.Println(result)

	if loginCount%2 == 0 {
		fmt.Println("Number is even")
	} else {
		fmt.Println("Number is odd")
	}

	if num := 3; num < 10 {
		fmt.Println("Num is less than 10")
	} else {
		fmt.Println("Num is greater than 10")
	}

	// Switch cases

	rand.Seed(time.Now().UnixNano())
	diceNum := rand.Intn(6) + 1

	fmt.Println("Value of dice is ", diceNum)

	switch diceNum {
	case 1:
	case 2:
	case 3:
	case 4:
	case 5:
		fmt.Printf("You can move %d spots", diceNum)
	case 6:
		fmt.Printf("You can move %d spots, you can move also", diceNum)
	}

	switch diceNum {
	case 1:
		fmt.Println("You can move 1 spots\n")
	case 2:
		fmt.Println("You can move 2 spots\n")
	case 3:
		fmt.Println("You can move 3 spots\n")
	case 4:
		fmt.Println("You can move 4 spots\n")
		fallthrough
	case 5:
		fmt.Println("You can move 5 spots\n")
	case 6:
		fmt.Printf("You can move %d spots, you can move also\n", diceNum)
	}

	//loops
	days := []string{"Sunday", "Tuesday", "Wednesday", "Friday", "Saturday"}
	fmt.Println(days)

	// for d := 0; d < len(days); d++ {
	// 	fmt.Printf("Value %v\n", days[d])
	// }

	// for i := range days {
	// 	fmt.Printf("Value %v\n", days[i])
	// }

	// for i, v := range days {
	// 	fmt.Printf("Index is %v and value is %v\n", i, v)
	// }
	for _, v := range days {
		fmt.Printf("value is %v\n", v)
	}

	rogueValues := 1

	for rogueValues < 10 {

		if rogueValues == 2 {
			goto basit
		}

		if rogueValues == 5 {
			// break
			rogueValues++
			continue
		}

		fmt.Println("Rogue is value is", rogueValues)
		rogueValues++
	}

basit:
	fmt.Println("Jumping at goto label basit")

}
