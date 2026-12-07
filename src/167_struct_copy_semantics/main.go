package main

import "fmt"

type P struct{ N int }

func main() {
	a := P{1}
	b := a // copy
	b.N = 2
	c := &a // alias
	c.N = 3
	fmt.Println(a, b, *c)
}
