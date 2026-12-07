package main

import (
	"fmt"
	"strings"
)

func main() {
	key, value, found := strings.Cut("name=gopher", "=")
	fmt.Println(key, value, found)
}
