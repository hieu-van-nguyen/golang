package main

import "fmt"

func sum(nums ...int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

func main() {
	nums := []int{1, 2, 3, 4}
	fmt.Println(sum(nums...)) // spread a slice into variadic args
}
