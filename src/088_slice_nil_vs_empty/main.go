package main

import "fmt"

func main() {
	var a []int  // nil slice
	b := []int{} // empty, non-nil
	fmt.Println(a == nil, len(a))
	fmt.Println(b == nil, len(b))
}
