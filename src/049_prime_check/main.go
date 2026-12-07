package main

import "fmt"

func main() {
	n := 29
	isPrime := n > 1
	for i := 2; i*i <= n; i++ {
		if n%i == 0 {
			isPrime = false
			break
		}
	}
	fmt.Println(n, "is prime:", isPrime)
}
