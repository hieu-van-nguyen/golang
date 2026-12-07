package main

import "fmt"

func main() {
	s := "Go"
	for i := 0; i < len(s); i++ {
		fmt.Println(i, s[i])
	}
}
