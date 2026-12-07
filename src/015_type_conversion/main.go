package main

import "fmt"

func main() {
	i := 42
	f := float64(i)
	u := uint8(i)
	fmt.Println(i, f, u)

	g := 3.99
	fmt.Println(int(g)) // truncates toward zero
}
