package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Println("args:", len(os.Args) >= 1) // os.Args[0] is the program
	v, ok := os.LookupEnv("SOME_UNSET_VAR_12345")
	fmt.Printf("%q %t\n", v, ok)
	os.Setenv("MY_VAR", "hello")
	fmt.Println(os.Getenv("MY_VAR"))
}
