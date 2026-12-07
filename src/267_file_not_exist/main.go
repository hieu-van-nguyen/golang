package main

import (
	"errors"
	"fmt"
	"os"
)

func main() {
	_, err := os.ReadFile("/definitely/not/here.txt")
	fmt.Println(errors.Is(err, os.ErrNotExist))
}
