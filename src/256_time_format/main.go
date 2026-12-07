package main

import (
	"fmt"
	"time"
)

func main() {
	t := time.Date(2024, time.March, 15, 14, 30, 0, 0, time.UTC)
	fmt.Println(t.Format("2006-01-02")) // reference date layout
	fmt.Println(t.Format("Jan 2, 2006 at 3:04PM"))
	fmt.Println(t.Format(time.RFC3339))
}
