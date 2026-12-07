package main

import "fmt"

func main() {
	fruits := [3]string{"apple", "banana", "cherry"}
	for i, f := range fruits {
		fmt.Println(i, f)
	}
}
