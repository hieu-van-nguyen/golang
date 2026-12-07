package main

import "fmt"

type Person struct {
	Name string
	Age  int
}

func main() {
	var p Person
	p.Name = "Alice"
	p.Age = 30
	fmt.Println(p)
}
