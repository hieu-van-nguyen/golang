package main

import "fmt"

func main() {
	// Define and call immediately.
	result := func(a, b int) int {
		return a * b
	}(6, 7)
	fmt.Println(result)
}
