package main

import "fmt"

func main() {
	done := make(chan struct{})
	go func() {
		fmt.Println("working...")
		close(done) // closing signals every receiver
	}()
	<-done
	fmt.Println("finished")
}
