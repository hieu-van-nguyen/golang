package main

import (
	"fmt"
	"io"
	"strings"
)

func main() {
	r := strings.NewReader("data from a reader")
	b, err := io.ReadAll(r)
	fmt.Println(string(b), err)
}
