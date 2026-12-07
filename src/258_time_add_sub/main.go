package main

import (
	"fmt"
	"time"
)

func main() {
	a := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	b := a.Add(36 * time.Hour)
	fmt.Println(b)
	fmt.Println(b.Sub(a))
	fmt.Println(a.AddDate(0, 1, 15).Format("2006-01-02"))
	fmt.Println(a.Before(b), a.After(b))
}
