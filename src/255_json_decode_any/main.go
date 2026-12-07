package main

import (
	"encoding/json"
	"fmt"
)

func main() {
	var v map[string]any
	_ = json.Unmarshal([]byte(`{"n":1,"s":"x","list":[1,2],"ok":true}`), &v)
	fmt.Println(v["n"], v["s"], v["list"], v["ok"])
	fmt.Printf("%T\n", v["n"]) // numbers decode as float64
}
