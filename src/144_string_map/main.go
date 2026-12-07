package main

import (
	"fmt"
	"strings"
	"unicode"
)

func main() {
	// strings.Map applies a function to every rune.
	fmt.Println(strings.Map(unicode.ToUpper, "shout"))
	noDigits := strings.Map(func(r rune) rune {
		if unicode.IsDigit(r) {
			return -1 // drop the rune
		}
		return r
	}, "a1b2c3")
	fmt.Println(noDigits)
}
