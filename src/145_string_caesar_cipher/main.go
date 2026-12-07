package main

import "fmt"

func shift(s string, k int) string {
	out := []rune(s)
	for i, r := range out {
		switch {
		case r >= 'a' && r <= 'z':
			out[i] = 'a' + (r-'a'+rune(k))%26
		case r >= 'A' && r <= 'Z':
			out[i] = 'A' + (r-'A'+rune(k))%26
		}
	}
	return string(out)
}

func main() {
	enc := shift("Hello, Go!", 3)
	fmt.Println(enc)
	fmt.Println(shift(enc, 23)) // 26 - 3 decrypts
}
