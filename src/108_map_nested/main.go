package main

import "fmt"

func main() {
	users := map[string]map[string]string{
		"u1": {"name": "Ann", "role": "admin"},
		"u2": {"name": "Bo", "role": "dev"},
	}
	fmt.Println(users["u1"]["name"], users["u2"]["role"])
}
