package main

import "fmt"

func First[T any](s []T) T { return s[0] }

func main() {
	fmt.Println(First([]int{9, 8}))                // T inferred as int
	fmt.Println(First[string]([]string{"x", "y"})) // explicit
}
