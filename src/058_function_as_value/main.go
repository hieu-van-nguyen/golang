package main

import "fmt"

func square(x int) int { return x * x }

func main() {
	f := square // functions are first-class values
	fmt.Println(f(6))
}
