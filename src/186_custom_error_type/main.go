package main

import "fmt"

type ValidationError struct {
	Field string
	Msg   string
}

func (e *ValidationError) Error() string {
	return e.Field + ": " + e.Msg
}

func validate(age int) error {
	if age < 0 {
		return &ValidationError{"age", "must be non-negative"}
	}
	return nil
}

func main() {
	fmt.Println(validate(-1))
	fmt.Println(validate(5))
}
