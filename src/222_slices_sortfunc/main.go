package main

import (
	"cmp"
	"fmt"
	"slices"
)

type Person struct {
	Name string
	Age  int
}

func main() {
	people := []Person{{"Ann", 31}, {"Bob", 25}, {"Cy", 31}}
	slices.SortFunc(people, func(a, b Person) int {
		// age descending, then name ascending
		return cmp.Or(cmp.Compare(b.Age, a.Age), cmp.Compare(a.Name, b.Name))
	})
	fmt.Println(people)
}
