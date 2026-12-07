package main

import (
	"fmt"
	"strings"
)

func main() {
	text := "the quick brown fox jumps over the lazy dog the end"
	counts := map[string]int{}
	for _, w := range strings.Fields(text) {
		counts[w]++ // missing key starts at zero
	}
	fmt.Println(counts["the"], counts["fox"], counts["cat"])
}
