package main

import "fmt"

func main() {
	fmt.Printf("|%5d|\n", 42)
	fmt.Printf("|%-5d|\n", 42)
	fmt.Printf("|%05d|\n", 42)
	fmt.Printf("|%8.3f|\n", 3.14159)
	fmt.Printf("|%10s|\n", "go")
}
