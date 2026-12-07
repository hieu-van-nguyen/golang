package main

import (
	"errors"
	"fmt"
)

var (
	ErrEmpty   = errors.New("empty input")
	ErrTooLong = errors.New("input too long")
)

func check(s string) error {
	switch {
	case s == "":
		return ErrEmpty
	case len(s) > 5:
		return ErrTooLong
	}
	return nil
}

func main() {
	for _, in := range []string{"", "ok", "waytoolong"} {
		err := check(in)
		switch {
		case errors.Is(err, ErrEmpty):
			fmt.Println("empty!")
		case errors.Is(err, ErrTooLong):
			fmt.Println("too long!")
		default:
			fmt.Println("fine")
		}
	}
}
