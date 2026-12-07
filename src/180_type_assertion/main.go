package main

import "fmt"

func main() {
	var v any = "hello"
	s := v.(string) // panics if v is not a string
	fmt.Println(s, len(s))
}
