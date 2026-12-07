package main

import (
	"fmt"
	"sort"
)

func main() {
	m := map[string]int{"banana": 2, "apple": 5, "cherry": 7}
	// Map iteration order is random; sort the keys for stable output.
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Println(k, m[k])
	}
}
