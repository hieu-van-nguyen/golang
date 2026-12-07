package main

import (
	"fmt"
	"time"
)

func main() {
	start := time.Now()
	time.Sleep(10 * time.Millisecond)
	elapsed := time.Since(start)
	fmt.Println(elapsed >= 10*time.Millisecond)
	fmt.Println(90 * time.Minute) // Duration prints nicely
}
