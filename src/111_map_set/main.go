package main

import "fmt"

func main() {
	// map[T]struct{} is the idiomatic set (struct{} uses zero memory).
	set := map[string]struct{}{}
	set["a"] = struct{}{}
	set["b"] = struct{}{}
	set["a"] = struct{}{} // duplicate ignored
	_, has := set["a"]
	fmt.Println(len(set), has)
}
