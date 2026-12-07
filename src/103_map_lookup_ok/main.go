package main

import "fmt"

func main() {
	m := map[string]int{"a": 1}
	v, ok := m["a"]
	fmt.Println(v, ok)
	v, ok = m["z"] // missing key returns the zero value
	fmt.Println(v, ok)
}
