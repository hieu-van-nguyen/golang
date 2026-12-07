package main

import (
	"fmt"
	"strings"
)

func main() {
	s := "one one one"
	fmt.Println(strings.Replace(s, "one", "two", 2))
	fmt.Println(strings.ReplaceAll(s, "one", "1"))
}
