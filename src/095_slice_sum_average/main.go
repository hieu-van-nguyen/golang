package main

import "fmt"

func main() {
	nums := []float64{2, 4, 6, 8}
	sum := 0.0
	for _, n := range nums {
		sum += n
	}
	fmt.Println("sum:", sum, "avg:", sum/float64(len(nums)))
}
