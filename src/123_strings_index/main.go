package main

import (
	"fmt"
	"strings"
)

func main() {
	s := "chicken"
	fmt.Println(strings.Index(s, "ken"))
	fmt.Println(strings.Index(s, "dmr")) // -1 when not found
	fmt.Println(strings.LastIndex("go gopher", "go"))
}
