package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	welcome := "Welcome to pizza rating app"
	fmt.Println(welcome)
	fmt.Println("Please rate our pizza")

	reader := bufio.NewReader(os.Stdin)
	fmt.Println("Enter the rating for Pizza")
	input, _ := reader.ReadString('\n')

	numRating, err := strconv.ParseFloat(strings.TrimSpace(input), 64)

	if err != nil {
		fmt.Println(err)
	} else {

		fmt.Println("Added 1 to your rating ", numRating+1)
	}

}
