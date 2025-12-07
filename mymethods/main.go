package main

import "fmt"

func main() {
	user := User{Name: "Shabir", Email: "shabir@supy.io", Status: true, Age: 23}
	fmt.Println(user)
	fmt.Printf("User details %+v\n", user)
	fmt.Println("======================")
	fmt.Printf("Email %v\n", user.Email)
	fmt.Printf("Name %v\n", user.Name)

	user.GetStats()
	user.NewMail()
	fmt.Printf("Email %v\n", user.Email)
}

type User struct {
	Name   string
	Email  string
	Status bool
	Age    int
}

func (u User) GetStats() {
	fmt.Println("Is user active: ", u.Status)
}

func (u User) NewMail() {
	u.Email = "test@go.dev"
	fmt.Println("Email of this user is: ", u.Email)
}
