package main

import "fmt"

func main() {
	var m map[string]int        // nil map
	fmt.Println(m["x"], len(m)) // reading is safe
	// m["x"] = 1 // would panic: assignment to entry in nil map
	m = make(map[string]int)
	m["x"] = 1
	fmt.Println(m)
}
