package main

import "fmt"

func doubleAll(s []int) {
	for i := range s {
		s[i] *= 2 // modifies caller's data (shared array)
	}
}

func main() {
	nums := []int{1, 2, 3}
	doubleAll(nums)
	fmt.Println(nums)
}
