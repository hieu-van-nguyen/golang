package main

import "fmt"

func main() {
	s := []int{1, 2, 4, 5}
	i := 2
	s = append(s[:i], append([]int{3}, s[i:]...)...)
	fmt.Println(s)
}
