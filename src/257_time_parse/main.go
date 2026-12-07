package main

import (
	"fmt"
	"time"
)

func main() {
	t, err := time.Parse("2006-01-02", "2024-12-25")
	fmt.Println(t.Year(), t.Month(), t.Day(), err)
	_, err = time.Parse("2006-01-02", "not a date")
	fmt.Println(err != nil)
}
