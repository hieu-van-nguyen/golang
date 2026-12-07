package main

import "fmt"

func main() {
	a, b := 0b1100, 0b1010
	fmt.Printf("AND: %04b\n", a&b)
	fmt.Printf("OR:  %04b\n", a|b)
	fmt.Printf("XOR: %04b\n", a^b)
	fmt.Printf("CLR: %04b\n", a&^b)
}
