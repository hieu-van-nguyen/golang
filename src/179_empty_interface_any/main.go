package main

import "fmt"

func show(v any) { fmt.Printf("%v (%T)\n", v, v) }

func main() {
	show(42)
	show("text")
	show([]int{1, 2})
	show(nil)
}
