package main

import "fmt"

type Namer interface{ Name() string }

type T struct{ n string }

func (t *T) Name() string { return t.n }

func main() {
	// var x Namer = T{"a"} // compile error: method has pointer receiver
	var x Namer = &T{"a"}
	fmt.Println(x.Name())
}
