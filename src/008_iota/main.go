package main

import "fmt"

const (
	Sunday  = iota // 0
	Monday         // 1
	Tuesday        // 2
)

func main() {
	fmt.Println(Sunday, Monday, Tuesday)
}
