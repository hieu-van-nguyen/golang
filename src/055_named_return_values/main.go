package main

import "fmt"

func rectangle(w, h float64) (area, perimeter float64) {
	area = w * h
	perimeter = 2 * (w + h)
	return // naked return uses the named values
}

func main() {
	a, p := rectangle(3, 4)
	fmt.Println(a, p)
}
