package main

import "fmt"

func main() {
	n := 10
	result := 1
	for i := 2; i <= n; i++ {
		result *= i
	}
	fmt.Printf("%d! = %d\n", n, result)
}
