package main

import (
	"fmt"
	"regexp"
)

func main() {
	re := regexp.MustCompile(`^[a-z]+@[a-z]+\.com$`)
	fmt.Println(re.MatchString("gopher@golang.com"))
	fmt.Println(re.MatchString("not-an-email"))
}
