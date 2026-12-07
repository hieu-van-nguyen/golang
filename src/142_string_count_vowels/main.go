package main

import (
	"fmt"
	"strings"
)

func main() {
	count := 0
	for _, r := range strings.ToLower("Programming Language") {
		if strings.ContainsRune("aeiou", r) {
			count++
		}
	}
	fmt.Println("vowels:", count)
}
