package main

import (
	"fmt"
	"strings"
)

func main() {
	f := "report.pdf"
	fmt.Println(strings.HasPrefix(f, "rep"))
	fmt.Println(strings.HasSuffix(f, ".pdf"))
}
