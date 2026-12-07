package main

import (
	"fmt"
	"strings"
)

func main() {
	s := "Hello, Go"
	fmt.Println(strings.ToUpper(s))
	fmt.Println(strings.ToLower(s))
	fmt.Println(strings.ToTitle("go"))
}
