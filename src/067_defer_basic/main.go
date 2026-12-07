package main

import "fmt"

func main() {
	defer fmt.Println("runs last")
	fmt.Println("runs first")
}
