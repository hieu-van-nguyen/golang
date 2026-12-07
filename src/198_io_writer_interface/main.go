package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

func greet(w io.Writer) {
	fmt.Fprintln(w, "hello writer")
}

func main() {
	greet(os.Stdout) // write to the terminal
	var sb strings.Builder
	greet(&sb) // write to memory
	fmt.Printf("captured: %q\n", sb.String())
}
