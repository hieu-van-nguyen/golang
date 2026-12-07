package main

import "fmt"

type Operation func(int, int) int

func main() {
	var add Operation = func(a, b int) int { return a + b }
	var mul Operation = func(a, b int) int { return a * b }
	fmt.Println(add(3, 4), mul(3, 4))
}
