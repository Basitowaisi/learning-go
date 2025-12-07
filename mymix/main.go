package main

import (
	"crypto/rand"
	"fmt"
	"math/big"
	// "math/rand"
)

func main() {
	//random number
	// rand.NewSource(time.Now().UnixNano())
	// random := rand.Intn(1000)
	randomFromCypto, err := rand.Int(rand.Reader, big.NewInt(1000))

	if err != nil {
		panic(err)
	}

	fmt.Println(randomFromCypto)
}
