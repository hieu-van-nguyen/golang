package main

import (
	"encoding/json"
	"fmt"
)

type User struct {
	ID       int    `json:"id"`
	Email    string `json:"email"`
	Password string `json:"-"`              // never encoded
	Nick     string `json:"nick,omitempty"` // omitted when empty
}

func main() {
	b, _ := json.Marshal(User{ID: 1, Email: "a@b.c", Password: "secret"})
	fmt.Println(string(b))
}
