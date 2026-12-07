package main

import (
	"fmt"
	"strconv"
)

func parseAndDouble(s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("parseAndDouble: %w", err)
	}
	return n * 2, nil
}

func main() {
	fmt.Println(parseAndDouble("21"))
	fmt.Println(parseAndDouble("x"))
}
