package main

import "fmt"

func main() {
	user := User{Name: "Shabir", Email: "shabir@supy.io", Status: true, Age: 23}
	fmt.Println(user)
	fmt.Printf("User details %+v\n", user)
	fmt.Println("======================")
	fmt.Printf("Email %v\n", user.Email)
	fmt.Printf("Name %v\n", user.Name)
}

type User struct {
	Name   string
	Email  string
	Status bool
	Age    int
}
