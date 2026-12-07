package main

import "fmt"

func main() {
	count := 0
	for {
		count++
		if count == 3 {
			break
		}
	}
	fmt.Println("stopped at", count)
}
