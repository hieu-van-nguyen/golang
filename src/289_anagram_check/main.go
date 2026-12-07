package main

import (
	"fmt"
	"slices"
	"strings"
)

func sorted(s string) []rune {
	r := []rune(strings.ToLower(s))
	slices.Sort(r)
	return r
}

func isAnagram(a, b string) bool {
	return slices.Equal(sorted(a), sorted(b))
}

func main() {
	fmt.Println(isAnagram("Listen", "Silent"), isAnagram("Go", "No"))
}
