package main

import (
	"fmt"
	"slices"
)

func main() {
	fmt.Println(slices.Equal([]int{1, 2}, []int{1, 2}))
	dups := []int{1, 1, 2, 2, 2, 3}
	fmt.Println(slices.Compact(dups))
}
