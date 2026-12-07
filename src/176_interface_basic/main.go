package main

import "fmt"

type Shape interface {
	Area() float64
}

type Square struct{ S float64 }

func (s Square) Area() float64 { return s.S * s.S }

func main() {
	var sh Shape = Square{4}
	fmt.Println(sh.Area())
}
