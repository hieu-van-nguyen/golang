package main

import (
	"errors"
	"fmt"
)

func main() {
	base := errors.New("disk full")
	wrapped := fmt.Errorf("save failed: %w", base) // %w wraps
	fmt.Println(wrapped)
	fmt.Println(errors.Unwrap(wrapped) == base)
}
