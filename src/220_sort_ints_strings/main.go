package main

import (
	"fmt"
	"sort"
)

func main() {
	ints := []int{4, 2, 9}
	sort.Ints(ints)
	strs := []string{"b", "c", "a"}
	sort.Strings(strs)
	fmt.Println(ints, strs)
	sort.Sort(sort.Reverse(sort.IntSlice(ints)))
	fmt.Println(ints)
}
