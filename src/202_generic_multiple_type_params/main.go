package main

import "fmt"

func Swap[A, B any](a A, b B) (B, A) {
	return b, a
}

func main() {
	x, y := Swap(1, "one")
	fmt.Println(x, y)
}
