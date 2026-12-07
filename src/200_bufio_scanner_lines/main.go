package main

import (
	"bufio"
	"fmt"
	"strings"
)

func main() {
	input := "line one\nline two\nline three"
	sc := bufio.NewScanner(strings.NewReader(input))
	for n := 1; sc.Scan(); n++ {
		fmt.Printf("%d: %s\n", n, sc.Text())
	}
}
