package main

import (
	"fmt"
	"iter"
	"slices"
)

func Evens(limit int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := 0; i <= limit; i += 2 {
			if !yield(i) {
				return
			}
		}
	}
}

func main() {
	fmt.Println(slices.Collect(Evens(10)))
}
