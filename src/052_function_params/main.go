package main

import "fmt"

func greet(name string, times int) {
	for i := 0; i < times; i++ {
		fmt.Println("Hi,", name)
	}
}

func main() {
	greet("Gopher", 2)
}
