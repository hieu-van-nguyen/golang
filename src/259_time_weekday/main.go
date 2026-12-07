package main

import (
	"fmt"
	"time"
)

func main() {
	t := time.Date(2024, 7, 4, 0, 0, 0, 0, time.UTC)
	fmt.Println(t.Weekday(), t.YearDay())
	fmt.Println(t.Weekday() == time.Thursday)
}
