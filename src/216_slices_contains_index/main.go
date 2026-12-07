package main

import (
	"fmt"
	"slices"
)

func main() {
	s := []string{"a", "b", "c"}
	fmt.Println(slices.Contains(s, "b"))
	fmt.Println(slices.Index(s, "c"), slices.Index(s, "z"))
}
