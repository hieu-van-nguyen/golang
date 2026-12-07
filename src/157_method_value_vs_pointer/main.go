package main

import "fmt"

type Box struct{ v int }

func (b Box) SetValue(n int)    { b.v = n } // modifies a copy
func (b *Box) SetPointer(n int) { b.v = n } // modifies the original

func main() {
	b := Box{1}
	b.SetValue(10)
	fmt.Println(b.v) // 1
	b.SetPointer(10)
	fmt.Println(b.v) // 10
}
