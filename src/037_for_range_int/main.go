package main

import "fmt"

func main() {
	// Go 1.22+: range over an integer.
	for i := range 3 {
		fmt.Println("iteration", i)
	}
}
