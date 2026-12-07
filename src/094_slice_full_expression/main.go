package main

import "fmt"

func main() {
	s := []int{1, 2, 3, 4, 5}
	t := s[1:3:3] // [low:high:max] limits capacity
	fmt.Println(t, len(t), cap(t))
	t = append(t, 99) // reallocates; s is untouched
	fmt.Println(s, t)
}
