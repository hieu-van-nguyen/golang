package main

import (
	"flag"
	"fmt"
)

func main() {
	// Real programs use flag.Parse(); a FlagSet lets us pass args explicitly.
	fs := flag.NewFlagSet("demo", flag.ExitOnError)
	name := fs.String("name", "world", "who to greet")
	n := fs.Int("n", 1, "repeat count")
	verbose := fs.Bool("v", false, "verbose")
	fs.Parse([]string{"-name", "Gopher", "-n", "2", "-v"})
	fmt.Println(*name, *n, *verbose)
}
