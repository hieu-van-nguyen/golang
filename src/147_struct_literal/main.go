package main

import "fmt"

type Point struct {
	X, Y int
}

func main() {
	a := Point{1, 2}       // positional
	b := Point{Y: 5, X: 4} // named (preferred)
	c := Point{}           // zero value
	fmt.Println(a, b, c)
	fmt.Printf("%+v\n", b) // include field names
}
