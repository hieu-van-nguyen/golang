package main

import "fmt"

func Reduce[T, A any](s []T, init A, f func(A, T) A) A {
	acc := init
	for _, v := range s {
		acc = f(acc, v)
	}
	return acc
}

func main() {
	sum := Reduce([]int{1, 2, 3, 4}, 0, func(a, n int) int { return a + n })
	fmt.Println(sum)
	joined := Reduce([]string{"a", "b", "c"}, "", func(a, s string) string { return a + s })
	fmt.Println(joined)
}
