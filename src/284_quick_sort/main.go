package main

import "fmt"

func quickSort(a []int) []int {
	if len(a) < 2 {
		return a
	}
	pivot := a[0]
	var less, more []int
	for _, v := range a[1:] {
		if v <= pivot {
			less = append(less, v)
		} else {
			more = append(more, v)
		}
	}
	out := append(quickSort(less), pivot)
	return append(out, quickSort(more)...)
}

func main() {
	fmt.Println(quickSort([]int{10, 7, 8, 9, 1, 5}))
}
