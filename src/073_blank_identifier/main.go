package main

import "fmt"

func pair() (int, string) { return 1, "one" }

func main() {
	_, name := pair() // ignore the first value
	fmt.Println(name)
}
