package main

import "fmt"

func main() {
	a, b := true, false
	fmt.Println("AND:", a && b)
	fmt.Println("OR:", a || b)
	fmt.Println("NOT:", !a)
}
