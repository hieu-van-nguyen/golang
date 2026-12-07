package main

import "fmt"

func main() {
	row := []int{1}
	for i := 0; i < 6; i++ {
		fmt.Println(row)
		next := make([]int, len(row)+1)
		next[0], next[len(row)] = 1, 1
		for j := 1; j < len(row); j++ {
			next[j] = row[j-1] + row[j]
		}
		row = next
	}
}
