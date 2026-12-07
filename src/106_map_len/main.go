package main

import "fmt"

func main() {
	m := map[int]string{1: "one", 2: "two"}
	fmt.Println(len(m))
	m[3] = "three"
	fmt.Println(len(m))
}
