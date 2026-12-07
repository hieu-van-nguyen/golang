package main

import "fmt"

type MyErr struct{}

func (*MyErr) Error() string { return "my error" }

func bad() error {
	var e *MyErr = nil
	return e // non-nil interface holding a nil pointer!
}

func good() error { return nil }

func main() {
	fmt.Println(bad() == nil)  // false
	fmt.Println(good() == nil) // true
}
