package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	dir, _ := os.MkdirTemp("", "demo")
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "note.txt")

	err := os.WriteFile(path, []byte("hello file\n"), 0o644)
	fmt.Println("write err:", err)
	data, err := os.ReadFile(path)
	fmt.Printf("%q %v\n", data, err)
}
