package main

import (
	"errors"
	"fmt"
)

type CodeError struct{ Code int }

func (e *CodeError) Error() string { return fmt.Sprint("code ", e.Code) }

func run() error {
	return fmt.Errorf("run: %w", &CodeError{404})
}

func main() {
	var ce *CodeError
	if errors.As(run(), &ce) {
		fmt.Println("got code", ce.Code)
	}
}
