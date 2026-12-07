package main

import "fmt"

func byValue(n int)    { n = 99 }
func byPointer(n *int) { *n = 99 }

func main() {
	a, b := 1, 1
	byValue(a)
	byPointer(&b)
	fmt.Println(a, b) // 1 99
}
