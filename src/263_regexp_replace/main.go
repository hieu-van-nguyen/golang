package main

import (
	"fmt"
	"regexp"
)

func main() {
	re := regexp.MustCompile(`\s+`)
	fmt.Println(re.ReplaceAllString("too    many   spaces", " "))
	digits := regexp.MustCompile(`\d`)
	fmt.Println(digits.ReplaceAllString("a1b2c3", "#"))
}
