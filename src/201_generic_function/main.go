package main

import "fmt"

func Print[T any](v T) {
	fmt.Printf("%v (%T)\n", v, v)
}

func main() {
	Print(1)
	Print("two")
	Print(3.0)
}
