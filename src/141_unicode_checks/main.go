package main

import (
	"fmt"
	"unicode"
)

func main() {
	for _, r := range "aZ5 !" {
		fmt.Printf("%q letter=%t digit=%t space=%t upper=%t\n",
			r, unicode.IsLetter(r), unicode.IsDigit(r), unicode.IsSpace(r), unicode.IsUpper(r))
	}
}
