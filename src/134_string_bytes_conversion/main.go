package main

import "fmt"

func main() {
	b := []byte("hey")
	b[0] = 'H' // strings are immutable, byte slices are not
	fmt.Println(b, string(b))
}
