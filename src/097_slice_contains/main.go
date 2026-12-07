package main

import "fmt"

func contains(s []string, target string) bool {
	for _, v := range s {
		if v == target {
			return true
		}
	}
	return false
}

func main() {
	names := []string{"ann", "bob", "cy"}
	fmt.Println(contains(names, "bob"), contains(names, "zed"))
}
