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
	var p Person
	err := json.Unmarshal([]byte(`{"Name":"Bob","Age":25}`), &p)
	fmt.Println(p, err)
}
