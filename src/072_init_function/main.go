package main

import "fmt"

func init() {
	fmt.Println("init runs before main")
}

func main() {
	fmt.Println("main runs")
}
