package main

import "fmt"

type Speaker interface{ Speak() string }

type Dog struct{}
type Cat struct{}

func (Dog) Speak() string { return "Woof" }
func (Cat) Speak() string { return "Meow" }

func main() {
	animals := []Speaker{Dog{}, Cat{}, Dog{}}
	for _, a := range animals {
		fmt.Println(a.Speak())
	}
}
