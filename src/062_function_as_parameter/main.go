package main

import "fmt"

func apply(x int, f func(int) int) int {
	return f(x)
}

func main() {
	double := func(n int) int { return n * 2 }
	fmt.Println(apply(5, double))
}
