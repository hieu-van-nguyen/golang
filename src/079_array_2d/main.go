package main

import "fmt"

func main() {
	var grid [2][3]int
	for i := 0; i < 2; i++ {
		for j := 0; j < 3; j++ {
			grid[i][j] = i*3 + j
		}
	}
	fmt.Println(grid)
}
