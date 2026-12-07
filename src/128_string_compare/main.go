package main

import "fmt"

func main() {
	fmt.Println("apple" == "apple")
	fmt.Println("apple" < "banana") // lexicographic
	fmt.Println("Zebra" < "apple")  // uppercase sorts first
}
