package main

import (
	"fmt"
	"strings"
)

func main() {
	parts := strings.Split("a,b,c,d", ",")
	fmt.Println(parts, len(parts))
	fmt.Println(strings.Join(parts, "-"))
}
