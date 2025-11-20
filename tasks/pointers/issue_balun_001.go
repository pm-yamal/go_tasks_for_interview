// Исправить код

package main

import "fmt"

func process1(temp **int32) { // 100
	var value2 int32 = 200
	*temp = &value2 // 200, локально
}

func main() {
	var value1 int32 = 100
	pointer := &value1

	fmt.Println("value:", *pointer) // 100
	fmt.Println("adress:", pointer) // адрес ячейки памяти

	process1(&pointer)

	fmt.Println("value:", *pointer) // 200, без изменений
	fmt.Println("adress:", pointer) // адрес ячейки памяти
}
