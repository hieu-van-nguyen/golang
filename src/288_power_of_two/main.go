package main

import "fmt"

func isPowerOfTwo(n int) bool {
	return n > 0 && n&(n-1) == 0 // a power of two has exactly one bit set
}

func main() {
	for _, n := range []int{1, 6, 16, 18, 64} {
		fmt.Println(n, isPowerOfTwo(n))
	}
}
