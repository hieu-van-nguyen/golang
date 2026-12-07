package main

import "fmt"

type Rect struct{ W, H float64 }

func (r Rect) Area() float64 {
	return r.W * r.H
}

func main() {
	r := Rect{3, 4}
	fmt.Println(r.Area())
}
