package main

import "fmt"

func selectionSort(a []int) {
	for i := range a {
		min := i
		for j := i + 1; j < len(a); j++ {
			if a[j] < a[min] {
				min = j
			}
		}
		a[i], a[min] = a[min], a[i]
	}
}

func main() {
	a := []int{64, 25, 12, 22, 11}
	selectionSort(a)
	fmt.Println(a)
}
