package main

import "fmt"

func main() {
	var v any = 42
	if s, ok := v.(string); ok {
		fmt.Println("string:", s)
	} else if n, ok := v.(int); ok {
		fmt.Println("int:", n)
	}
}
