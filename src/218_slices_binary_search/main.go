package main

import (
	"fmt"
	"slices"
)

func main() {
	sorted := []int{1, 3, 5, 7, 9}
	i, found := slices.BinarySearch(sorted, 7)
	fmt.Println(i, found)
	i, found = slices.BinarySearch(sorted, 4)
	fmt.Println(i, found) // insertion point
}
