package main

import "fmt"

func main() {
	s := make([]int, 3, 10) // length 3, capacity 10
	fmt.Println(s, len(s), cap(s))
}
