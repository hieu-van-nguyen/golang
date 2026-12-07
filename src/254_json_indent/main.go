package main

import (
	"encoding/json"
	"fmt"
)

func main() {
	data := map[string]any{"name": "gopher", "langs": []string{"go", "c"}}
	b, _ := json.MarshalIndent(data, "", "  ")
	fmt.Println(string(b))
}
