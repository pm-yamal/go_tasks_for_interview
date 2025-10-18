// Что выведет код

package main

import "fmt"

type Count int

func (c Count) Increment() {
	c++
}

func main() {
	var count Count
	count.Increment()
	fmt.Println(count) // 0 т.к. в метод Increment передана копия переменной count
}
