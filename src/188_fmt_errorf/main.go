package main

import "fmt"

func find(id int) error {
	return fmt.Errorf("user %d not found", id)
}

func main() {
	fmt.Println(find(42))
}
