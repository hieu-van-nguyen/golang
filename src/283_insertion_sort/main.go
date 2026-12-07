package main

import "fmt"

func insertionSort(a []int) {
	for i := 1; i < len(a); i++ {
		key := a[i]
		j := i - 1
		for j >= 0 && a[j] > key {
			a[j+1] = a[j]
			j--
		}
		a[j+1] = key
	}
}

func main() {
	a := []int{12, 11, 13, 5, 6}
	insertionSort(a)
	fmt.Println(a)
}
