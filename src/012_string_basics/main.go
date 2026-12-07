package main

import "fmt"

func main() {
	s := "Hello, Go"
	fmt.Println(s, len(s))
	fmt.Println(s[0], string(s[0]))
	fmt.Println(s + "!")
}
