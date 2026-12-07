package main

import (
	"fmt"
	"regexp"
)

func main() {
	re := regexp.MustCompile(`\d+`)
	text := "order 66 shipped 3 items on day 12"
	fmt.Println(re.FindString(text))
	fmt.Println(re.FindAllString(text, -1))
}
