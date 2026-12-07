package main

import "fmt"

type Point struct{ X, Y int }

func main() {
	a, b := Point{1, 2}, Point{1, 2}
	fmt.Println(a == b) // structs with comparable fields can use ==
	b.Y = 3
	fmt.Println(a == b)
}
