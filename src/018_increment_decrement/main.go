package main

import "fmt"

func main() {
	n := 5
	n++ // statement, not expression
	fmt.Println(n)
	n--
	fmt.Println(n)
}
