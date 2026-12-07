package main

import (
	"fmt"
	"math/rand/v2"
)

func main() {
	// A fixed seed gives the same sequence every run.
	r := rand.New(rand.NewPCG(1, 2))
	fmt.Println(r.IntN(100), r.IntN(100), r.IntN(100))
	// Top-level functions use a random seed:
	fmt.Println(rand.IntN(10) < 10)
}
