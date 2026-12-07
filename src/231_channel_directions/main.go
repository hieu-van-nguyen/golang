package main

import "fmt"

func producer(out chan<- int) { // send-only
	for i := 1; i <= 3; i++ {
		out <- i
	}
	close(out)
}

func consumer(in <-chan int) { // receive-only
	for v := range in {
		fmt.Println("got", v)
	}
}

func main() {
	ch := make(chan int)
	go producer(ch)
	consumer(ch)
}
