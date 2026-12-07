package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	dir, _ := os.MkdirTemp("", "demo")
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "log.txt")

	f, _ := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	w := bufio.NewWriter(f)
	for i := 1; i <= 3; i++ {
		fmt.Fprintf(w, "entry %d\n", i)
	}
	w.Flush()
	f.Close()

	rf, _ := os.Open(path)
	defer rf.Close()
	sc := bufio.NewScanner(rf)
	for sc.Scan() {
		fmt.Println(sc.Text())
	}
}
