package main

import "fmt"

func work() {
	fmt.Println("open resource")
	defer fmt.Println("close resource") // always runs on return
	fmt.Println("use resource")
}

func main() {
	work()
}
