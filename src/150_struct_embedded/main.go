package main

import "fmt"

type Animal struct{ Name string }

type Dog struct {
	Animal // embedded: fields are promoted
	Breed  string
}

func main() {
	d := Dog{Animal{"Rex"}, "Lab"}
	fmt.Println(d.Name, d.Animal.Name, d.Breed)
}
