package main

import (
	"errors"
	"fmt"
)

type Task struct {
	ID    int
	Title string
	Done  bool
}

type TodoList struct {
	tasks  []Task
	nextID int
}

func (l *TodoList) Add(title string) int {
	l.nextID++
	l.tasks = append(l.tasks, Task{ID: l.nextID, Title: title})
	return l.nextID
}

func (l *TodoList) Complete(id int) error {
	for i := range l.tasks {
		if l.tasks[i].ID == id {
			l.tasks[i].Done = true
			return nil
		}
	}
	return errors.New("task not found")
}

func (l *TodoList) Print() {
	for _, t := range l.tasks {
		mark := " "
		if t.Done {
			mark = "x"
		}
		fmt.Printf("[%s] %d. %s\n", mark, t.ID, t.Title)
	}
}

func main() {
	var l TodoList
	l.Add("learn Go basics")
	id := l.Add("write 300 examples")
	l.Add("build a project")
	_ = l.Complete(id)
	fmt.Println(l.Complete(99))
	l.Print()
}
