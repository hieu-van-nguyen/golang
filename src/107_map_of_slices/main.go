package main

import "fmt"

func main() {
	groups := map[string][]string{}
	groups["fruit"] = append(groups["fruit"], "apple", "pear")
	groups["veg"] = append(groups["veg"], "kale")
	fmt.Println(groups)
}
