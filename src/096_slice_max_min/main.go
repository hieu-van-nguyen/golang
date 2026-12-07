package main

import "fmt"

func main() {
	nums := []int{3, 9, 1, 7, 5}
	min, max := nums[0], nums[0]
	for _, n := range nums[1:] {
		if n < min {
			min = n
		}
		if n > max {
			max = n
		}
	}
	fmt.Println("min:", min, "max:", max)
}
