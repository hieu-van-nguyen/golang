package main

import "fmt"

func main() {
	ages := make(map[string]int)
	ages["alice"] = 30
	ages["bob"] = 25
	fmt.Println(ages["alice"], ages["bob"])
}
