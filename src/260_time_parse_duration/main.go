package main

import (
	"fmt"
	"time"
)

func main() {
	d, err := time.ParseDuration("1h30m45s")
	fmt.Println(d, err)
	fmt.Println(d.Minutes(), d.Seconds())
	fmt.Println(d.Round(time.Hour))
}
