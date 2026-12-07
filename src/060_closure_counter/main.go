package main

import "fmt"

func counter() func() int {
	count := 0
	return func() int {
		count++ // captured variable lives on
		return count
	}
}

func main() {
	next := counter()
	fmt.Println(next(), next(), next())
}
