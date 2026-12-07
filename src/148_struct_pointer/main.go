package main

import "fmt"

type Counter struct{ N int }

func main() {
	c := &Counter{}
	c.N++ // automatic dereference: same as (*c).N++
	c.N++
	fmt.Println(c.N, *c)
}
