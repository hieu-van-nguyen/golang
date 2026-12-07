package main

import "fmt"

func main() {
	var r rune = 'G'
	fmt.Println(r, string(r))
	smile := '😀'
	fmt.Printf("%c is U+%04X\n", smile, smile)
}
