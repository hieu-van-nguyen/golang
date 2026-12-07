package main

import "fmt"

type Node struct{ Val int }

func describe(n *Node) {
	if n == nil {
		fmt.Println("nil node")
		return
	}
	fmt.Println("node", n.Val)
}

func main() {
	var n *Node
	describe(n)
	describe(&Node{5})
}
