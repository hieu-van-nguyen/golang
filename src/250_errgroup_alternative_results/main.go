package main

import (
	"fmt"
	"sync"
)

type result struct {
	id  int
	val int
	err error
}

func main() {
	var wg sync.WaitGroup
	out := make([]result, 4)
	for i := range out {
		wg.Add(1)
		go func() {
			defer wg.Done()
			// each goroutine writes only its own slot: no mutex needed
			out[i] = result{id: i, val: i * 10}
		}()
	}
	wg.Wait()
	for _, r := range out {
		fmt.Println(r.id, r.val, r.err)
	}
}
