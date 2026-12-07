package main

import "fmt"

func main() {
	raw := `line one
line two\n is not an escape
	"quotes" are fine`
	fmt.Println(raw)
}
