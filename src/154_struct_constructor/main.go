package main

import "fmt"

type User struct {
	Name  string
	Email string
}

// NewUser is a conventional constructor function.
func NewUser(name, email string) *User {
	return &User{Name: name, Email: email}
}

func main() {
	u := NewUser("Ann", "ann@example.com")
	fmt.Println(*u)
}
