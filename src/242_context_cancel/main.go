package main

import (
	"context"
	"fmt"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // signal cancellation
	<-ctx.Done()
	fmt.Println(ctx.Err())
}
