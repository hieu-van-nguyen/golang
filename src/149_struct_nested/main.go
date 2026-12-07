package main

import "fmt"

type Address struct {
	City, Country string
}

type Employee struct {
	Name string
	Addr Address
}

func main() {
	e := Employee{"Ann", Address{"Berlin", "DE"}}
	fmt.Println(e.Name, e.Addr.City)
}
