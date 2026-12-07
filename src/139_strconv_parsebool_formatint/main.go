package main

import (
	"fmt"
	"strconv"
)

func main() {
	b, _ := strconv.ParseBool("true")
	fmt.Println(b)
	fmt.Println(strconv.FormatInt(255, 2))  // binary
	fmt.Println(strconv.FormatInt(255, 16)) // hex
	n, _ := strconv.ParseInt("ff", 16, 64)
	fmt.Println(n)
}
