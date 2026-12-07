package main

import "fmt"

func main() {
	s := []int{0, 1, 2, 3, 4, 5}
	fmt.Println(s[1:4]) // [1 2 3]
	fmt.Println(s[:3])  // [0 1 2]
	fmt.Println(s[3:])  // [3 4 5]
	fmt.Println(s[:])   // all
}
