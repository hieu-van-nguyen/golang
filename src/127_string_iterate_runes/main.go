package main

import "fmt"

func main() {
	// range decodes UTF-8: i is the byte offset, r is the rune.
	for i, r := range "héy" {
		fmt.Printf("%d: %c\n", i, r)
	}
}
