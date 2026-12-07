package main

import "fmt"

func main() {
	m := map[string]int{"one": 1, "two": 2, "three": 3}
	inv := make(map[int]string, len(m))
	for k, v := range m {
		inv[v] = k
	}
	fmt.Println(inv[1], inv[2], inv[3])
}
