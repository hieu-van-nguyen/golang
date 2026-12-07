package main

import (
	"fmt"
	"math"
)

func main() {
	fmt.Println(math.Sqrt(144))
	fmt.Println(math.Pow(2, 10))
	fmt.Println(math.Abs(-3.5))
	fmt.Println(math.Floor(2.7), math.Ceil(2.1), math.Round(2.5))
	fmt.Printf("%.4f\n", math.Pi)
	fmt.Println(math.Max(3, 8), math.Min(3, 8))
}
