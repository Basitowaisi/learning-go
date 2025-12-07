package main

import "fmt"

func main() {
	languages := make(map[string]string)
	languages["JS"] = "javascript"
	languages["rb"] = "ruby"
	languages["php"] = "php"

	fmt.Println(languages)
	fmt.Println("JS shorts for: ", languages["JS"])
	fmt.Println("rb shorts for: ", languages["rb"])
	fmt.Println("php shorts for: ", languages["php"])

	delete(languages, "rb")
	fmt.Println(languages)

	// loops

	for k, v := range languages {
		fmt.Printf("For key %v, value is %v \n", k, v)
	}
	for _, v := range languages {
		fmt.Printf("value is %v \n", v)
	}

}
