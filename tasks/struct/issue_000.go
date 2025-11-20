// Что выведет код и почему

package main

import "fmt"

type Parent struct{}

func (p *Parent) Print() {
	fmt.Println("parent")
}

type Child struct {
	Parent
}

func (c *Child) Print() {
	fmt.Println("child")
}

func main() {
	var x Child
	x.Print()
}

// Выедет только "child", для вывода "parent" необходимо явно обратиться к встроенному полю x.Parent.Print()
