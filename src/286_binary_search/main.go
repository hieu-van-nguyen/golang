package main

import "fmt"

func binarySearch(a []int, target int) int {
	lo, hi := 0, len(a)-1
	for lo <= hi {
		mid := lo + (hi-lo)/2
		switch {
		case a[mid] == target:
			return mid
		case a[mid] < target:
			lo = mid + 1
		default:
			hi = mid - 1
		}
	}
	return -1
}

func main() {
	a := []int{2, 5, 8, 12, 16, 23, 38}
	fmt.Println(binarySearch(a, 23), binarySearch(a, 7))
}
