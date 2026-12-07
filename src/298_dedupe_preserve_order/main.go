package main

import "fmt"

func dedupe(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range in {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

func main() {
	fmt.Println(dedupe([]string{"b", "a", "b", "c", "a"}))
}
