package main

import (
	"errors"
	"fmt"
)

var ErrNotFound = errors.New("not found")

func lookup() error {
	return fmt.Errorf("lookup key: %w", ErrNotFound)
}

func main() {
	err := lookup()
	fmt.Println(err == ErrNotFound)          // false: it's wrapped
	fmt.Println(errors.Is(err, ErrNotFound)) // true: walks the chain
}
