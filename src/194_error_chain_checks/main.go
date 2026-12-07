package main

import (
	"errors"
	"fmt"
)

func step(n int) error {
	if n == 3 {
		return errors.New("step 3 failed")
	}
	return nil
}

func main() {
	for i := 1; i <= 5; i++ {
		if err := step(i); err != nil {
			fmt.Println("abort:", err)
			return
		}
		fmt.Println("step", i, "ok")
	}
}
