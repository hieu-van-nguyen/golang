package main

import "fmt"

func mapInts(nums []int, f func(int) int) []int {
	out := make([]int, 0, len(nums))
	for _, n := range nums {
		out = append(out, f(n))
	}
	return out
}

func main() {
	fmt.Println(mapInts([]int{1, 2, 3}, func(n int) int { return n * n }))
}
