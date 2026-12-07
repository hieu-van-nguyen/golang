package main

import "fmt"

var global = "package level"

func main() {
	local := "function level"
	{
		block := "block level"
		fmt.Println(global, local, block)
	}
	// fmt.Println(block) // compile error: undefined
	fmt.Println(global, local)
}
