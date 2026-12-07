package main

import (
	"bytes"
	"fmt"
)

func main() {
	b := []byte("Go is great")
	fmt.Println(bytes.Contains(b, []byte("is")))
	fmt.Println(string(bytes.ToUpper(b)))
	fmt.Println(bytes.Equal([]byte("a"), []byte("a")))
}
