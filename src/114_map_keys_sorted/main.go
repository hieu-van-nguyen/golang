package main

import (
	"fmt"
	"maps"
	"slices"
)

func main() {
	m := map[string]int{"z": 26, "a": 1, "m": 13}
	keys := slices.Sorted(maps.Keys(m))
	fmt.Println(keys)
}
