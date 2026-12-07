package main

import "fmt"

func main() {
	ch := make(chan int)
	go func() {
		defer close(ch)
		for i := 0; i < 5; i++ {
			ch <- i
		}
	}()
	for v := range ch { // loop ends when channel is closed
		fmt.Print(v, " ")
	}
	fmt.Println()
}
