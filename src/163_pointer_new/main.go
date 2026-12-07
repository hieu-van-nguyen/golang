package main

import "fmt"

func main() {
	p := new(int) // allocates a zeroed int, returns *int
	fmt.Println(*p)
	*p = 7
	fmt.Println(*p)
}
