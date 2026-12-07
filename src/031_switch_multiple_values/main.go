package main

import "fmt"

func main() {
	ch := 'e'
	switch ch {
	case 'a', 'e', 'i', 'o', 'u':
		fmt.Println("vowel")
	default:
		fmt.Println("consonant")
	}
}
