package main

import (
	"fmt"
	"log"
	"mymongoapi/router"
	"net/http"
)

func main() {
	fmt.Println("Mongodb API")
	router := router.Router()

	fmt.Println("Starting server at http://localhost:4000")
	log.Fatal(http.ListenAndServe(":4000", router))
	fmt.Println("Started server at http://localhost:4000")
}
