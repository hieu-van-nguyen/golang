package main

import "fmt"

type Counter struct{ n int }

// Pointer receiver can modify the original.
func (c *Counter) Inc() { c.n++ }

func main() {
	c := Counter{}
	c.Inc()
	c.Inc()
	fmt.Println(c.n)
}
