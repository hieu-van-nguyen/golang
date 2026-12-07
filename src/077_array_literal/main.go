package main

import "fmt"

func main() {
	a := [3]string{"a", "b", "c"}
	b := [...]int{1, 2, 3, 4} // compiler counts the length
	fmt.Println(a, b, len(b))
}
