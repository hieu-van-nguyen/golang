package main

import "fmt"

func multiplier(factor int) func(int) int {
	return func(x int) int { return x * factor }
}

func main() {
	triple := multiplier(3)
	fmt.Println(triple(10))
}
