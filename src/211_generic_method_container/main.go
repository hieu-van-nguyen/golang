package main

import "fmt"

type List[T any] struct{ items []T }

func (l *List[T]) Add(v T)  { l.items = append(l.items, v) }
func (l *List[T]) Len() int { return len(l.items) }
func (l *List[T]) Each(f func(T)) {
	for _, v := range l.items {
		f(v)
	}
}

func main() {
	var l List[int]
	l.Add(10)
	l.Add(20)
	l.Each(func(n int) { fmt.Println(n) })
	fmt.Println("len:", l.Len())
}
