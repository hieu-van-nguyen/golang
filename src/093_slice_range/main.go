package main

import "fmt"

func main() {
	nums := []int{10, 20, 30}
	for i, v := range nums {
		fmt.Printf("index=%d value=%d\n", i, v)
	}
	for _, v := range nums { // ignore the index
		fmt.Print(v, " ")
	}
	fmt.Println()
}
