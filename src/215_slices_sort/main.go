package main

import (
	"fmt"
	"slices"
)

func main() {
	nums := []int{5, 2, 8, 1}
	slices.Sort(nums)
	fmt.Println(nums)
	words := []string{"pear", "apple", "fig"}
	slices.Sort(words)
	fmt.Println(words)
}
