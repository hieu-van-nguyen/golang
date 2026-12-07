package main

import (
	"fmt"
	"strings"
)

func rle(s string) string {
	var sb strings.Builder
	r := []rune(s)
	for i := 0; i < len(r); {
		j := i
		for j < len(r) && r[j] == r[i] {
			j++
		}
		fmt.Fprintf(&sb, "%d%c", j-i, r[i])
		i = j
	}
	return sb.String()
}

func main() {
	fmt.Println(rle("aaabccdddd"))
}
