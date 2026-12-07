package main

import "fmt"

type Num int

func (n Num) Double() Num { return n * 2 }

func main() {
	f := Num.Double // method expression: receiver becomes first arg
	fmt.Println(f(21))
	g := Num(5).Double // method value: receiver is bound
	fmt.Println(g())
}
