package main

import (
	"fmt"
	"sync"
)

func main() {
	var wg sync.WaitGroup
	for i := 1; i <= 3; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = i * i
		}()
	}
	wg.Wait() // block until all goroutines call Done
	fmt.Println("all goroutines finished")
}
