package main

import "fmt"

func main() {
	// Go has no while keyword; use for with a condition.
	n := 1
	for n < 100 {
		n *= 2
	}
	fmt.Println(n)
}
