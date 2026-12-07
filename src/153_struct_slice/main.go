package main

import "fmt"

type Book struct {
	Title  string
	Author string
}

func main() {
	books := []Book{
		{"Go in Action", "Kennedy"},
		{"The Go Programming Language", "Donovan"},
	}
	for _, b := range books {
		fmt.Printf("%s by %s\n", b.Title, b.Author)
	}
}
