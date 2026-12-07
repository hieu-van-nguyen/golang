package main

import "fmt"

func main() {
	fmt.Printf("%6s %8s\n", "C", "F")
	for c := -10; c <= 40; c += 10 {
		f := float64(c)*9/5 + 32
		fmt.Printf("%6d %8.1f\n", c, f)
	}
}
