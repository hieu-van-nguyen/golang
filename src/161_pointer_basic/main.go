package main

import "fmt"

func main() {
	x := 10
	p := &x         // address of x
	fmt.Println(*p) // dereference
	*p = 20
	fmt.Println(x)
}
