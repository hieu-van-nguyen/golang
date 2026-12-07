package main

import "fmt"

func main() {
	// Go breaks automatically; fallthrough continues to the next case.
	switch 1 {
	case 1:
		fmt.Println("one")
		fallthrough
	case 2:
		fmt.Println("two (via fallthrough)")
	case 3:
		fmt.Println("three")
	}
}
