package main

import "fmt"

func main() {
	temp := 25
	switch {
	case temp < 0:
		fmt.Println("freezing")
	case temp < 20:
		fmt.Println("cool")
	default:
		fmt.Println("warm")
	}
}
