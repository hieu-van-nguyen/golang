package main

import (
	"context"
	"fmt"
)

type ctxKey string

func main() {
	ctx := context.WithValue(context.Background(), ctxKey("user"), "alice")
	fmt.Println(ctx.Value(ctxKey("user")))
	fmt.Println(ctx.Value(ctxKey("missing")))
}
