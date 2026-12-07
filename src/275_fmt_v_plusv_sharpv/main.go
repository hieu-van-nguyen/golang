package main

import "fmt"

type P struct {
	Name string
	Age  int
}

func main() {
	p := P{"Ann", 30}
	fmt.Printf("%v\n", p)  // {Ann 30}
	fmt.Printf("%+v\n", p) // {Name:Ann Age:30}
	fmt.Printf("%#v\n", p) // main.P{Name:"Ann", Age:30}
	fmt.Printf("%T\n", p)
}
