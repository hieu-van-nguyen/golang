package main

import "fmt"

type Point struct{ X, Y int }

func main() {
	m := map[string]Point{"origin": {0, 0}, "p1": {3, 4}}
	fmt.Println(m["p1"].X, m["p1"].Y)
	// m["p1"].X = 9 // compile error: cannot assign to struct field in map
	p := m["p1"]
	p.X = 9
	m["p1"] = p
	fmt.Println(m["p1"])
}
