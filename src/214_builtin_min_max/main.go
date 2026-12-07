package main

import "fmt"

func main() {
	// min and max are builtins since Go 1.21.
	fmt.Println(min(3, 1, 2), max(3, 1, 2))
	fmt.Println(min(2.5, 1.5), max("a", "b"))
}
