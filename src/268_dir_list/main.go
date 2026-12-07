package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	dir, _ := os.MkdirTemp("", "demo")
	defer os.RemoveAll(dir)
	for _, n := range []string{"b.txt", "a.txt", "c.go"} {
		os.WriteFile(filepath.Join(dir, n), nil, 0o644)
	}
	entries, _ := os.ReadDir(dir) // sorted by name
	for _, e := range entries {
		fmt.Println(e.Name(), e.IsDir())
	}
}
