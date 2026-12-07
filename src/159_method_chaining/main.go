package main

import "fmt"

type Builder struct{ parts []string }

func (b *Builder) Add(s string) *Builder {
	b.parts = append(b.parts, s)
	return b // return receiver to allow chaining
}

func main() {
	b := &Builder{}
	b.Add("a").Add("b").Add("c")
	fmt.Println(b.parts)
}
