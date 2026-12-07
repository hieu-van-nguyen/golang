package main

import "fmt"

func main() {
	// v is scoped to the if/else chain only.
	if v := 42; v%2 == 0 {
		fmt.Println(v, "is even")
	} else {
		fmt.Println(v, "is odd")
	}
}
