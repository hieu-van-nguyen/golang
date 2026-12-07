package main

import "fmt"

func zero(a *[3]int) {
	for i := range a {
		a[i] = 0
	}
}

func main() {
	arr := [3]int{1, 2, 3}
	zero(&arr)
	fmt.Println(arr)
}
