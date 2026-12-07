package main

import (
	"fmt"
	"slices"
)

func main() {
	s := []int{3, 9, 4, 1}
	fmt.Println(slices.Max(s), slices.Min(s))
	slices.Reverse(s)
	fmt.Println(s)
}
