package main

import "fmt"

func main() {
	x := 1
	if true {
		x := 2 // new variable that shadows the outer x
		fmt.Println("inner:", x)
	}
	fmt.Println("outer:", x)
}
