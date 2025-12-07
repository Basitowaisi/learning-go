package main

import (
	"fmt"
	"io"
	"net/http"
)

var url = "https://google.com"

func main() {
	response, err := http.Get(url)

	if err != nil {
		panic(err)
	}

	fmt.Printf("response is of type %T\n", response)

	defer response.Body.Close()

	databytes, err := io.ReadAll(response.Body)

	if err != nil {
		panic(err)
	}

	content := string(databytes)

	fmt.Println(content)

}
