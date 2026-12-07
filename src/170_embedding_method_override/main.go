package main

import "fmt"

type Base struct{}

func (Base) Hello() string { return "hello from Base" }

type Derived struct{ Base }

func (Derived) Hello() string { return "hello from Derived" }

func main() {
	d := Derived{}
	fmt.Println(d.Hello())
	fmt.Println(d.Base.Hello())
}
