package main

import "fmt"

func main() {
	ch := make(chan int, 3) // buffered: sends don't block until full
	ch <- 1
	ch <- 2
	ch <- 3
	fmt.Println(len(ch), cap(ch))
	fmt.Println(<-ch, <-ch, <-ch)
}
