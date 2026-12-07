package main

import "fmt"

func main() {
	n := 7
	for i := 1; i <= 10; i++ {
		fmt.Printf("%d x %2d = %3d\n", n, i, n*i)
	}
}
