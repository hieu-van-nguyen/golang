package main

import (
	"fmt"
	"time"
)

func main() {
	t := time.NewTicker(5 * time.Millisecond)
	defer t.Stop()
	for i := 1; i <= 3; i++ {
		<-t.C
		fmt.Println("tick", i)
	}
}
