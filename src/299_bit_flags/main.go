package main

import "fmt"

type Perm uint8

const (
	Read  Perm = 1 << iota // 1
	Write                  // 2
	Exec                   // 4
)

func (p Perm) Has(f Perm) bool { return p&f != 0 }

func main() {
	p := Read | Write
	fmt.Println(p, p.Has(Write), p.Has(Exec))
	p |= Exec  // set
	p &^= Read // clear
	fmt.Printf("%03b\n", p)
}
