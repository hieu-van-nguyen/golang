package main

import "fmt"

func describe(v any) {
	switch x := v.(type) {
	case int:
		fmt.Println("int", x+1)
	case string:
		fmt.Println("string", len(x))
	case bool:
		fmt.Println("bool", !x)
	case []int:
		fmt.Println("slice of", len(x), "ints")
	default:
		fmt.Printf("unknown %T\n", x)
	}
}

func main() {
	describe(1)
	describe("go")
	describe(true)
	describe([]int{1, 2, 3})
	describe(2.5)
}
