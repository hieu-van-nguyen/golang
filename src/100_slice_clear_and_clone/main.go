package main

import (
	"fmt"
	"slices"
)

func main() {
	a := []int{1, 2, 3}
	b := slices.Clone(a)
	clear(a) // zeroes all elements
	fmt.Println(a, b)
}
