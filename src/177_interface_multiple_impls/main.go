package main

import (
	"fmt"
	"math"
)

type Shape interface{ Area() float64 }

type Circle struct{ R float64 }
type Rect struct{ W, H float64 }

func (c Circle) Area() float64 { return math.Pi * c.R * c.R }
func (r Rect) Area() float64   { return r.W * r.H }

func printArea(s Shape) { fmt.Printf("%.2f\n", s.Area()) }

func main() {
	printArea(Circle{1})
	printArea(Rect{2, 3})
}
