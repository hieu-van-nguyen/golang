package main

import (
	"fmt"
	"strconv"
)

func main() {
	// Ignoring errors hides bugs; use _ only when you are sure.
	n, _ := strconv.Atoi("oops")
	fmt.Println("ignored error, got", n)

	n, err := strconv.Atoi("oops")
	if err != nil {
		fmt.Println("handled:", err)
	}
	_ = n
}
