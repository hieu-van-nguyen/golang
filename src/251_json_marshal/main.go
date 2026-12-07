package main

import (
	"encoding/json"
	"fmt"
)

type Person struct {
	Name string
	Age  int
}

func main() {
	b, err := json.Marshal(Person{"Ann", 30})
	fmt.Println(string(b), err)
}
