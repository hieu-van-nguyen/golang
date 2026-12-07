package main

import (
	"fmt"
	"strings"
)

func main() {
	s := "golang is fun"
	fmt.Println(strings.Contains(s, "lang"))
	fmt.Println(strings.ContainsAny(s, "xyz"))
	fmt.Println(strings.Count(s, "n"))
}
