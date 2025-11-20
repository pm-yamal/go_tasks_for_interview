// Исправить код

package main

import "fmt"

type Count1 int

func (c *Count1) Increment() {
	*c++
}

func main() {
	var count Count1
	count.Increment()
	fmt.Println(count) // 1, т.к. в метод Increment теперь передается не копия, а указатель на переменную count
}
