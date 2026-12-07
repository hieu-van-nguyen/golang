package main

import "fmt"

func main() {
	s := []int{10, 20, 30, 40, 50}
	i := 2
	s = append(s[:i], s[i+1:]...)
	fmt.Println(s)
}
