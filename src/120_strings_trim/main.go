package main

import (
	"fmt"
	"strings"
)

func main() {
	fmt.Printf("%q\n", strings.TrimSpace("  padded  "))
	fmt.Println(strings.Trim("xxhixx", "x"))
	fmt.Println(strings.TrimLeft("xxhixx", "x"))
	fmt.Println(strings.TrimPrefix("prefix-body", "prefix-"))
	fmt.Println(strings.TrimSuffix("file.go", ".go"))
}
