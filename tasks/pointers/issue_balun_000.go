// Что выведет код

package main

import "fmt"

func process(temp *int32) { // 100
	var value2 int32 = 200
	temp = &value2 // 200, локально
}

func main() {
	var value1 int32 = 100
	pointer := &value1

	fmt.Println("value:", *pointer) // 100
	fmt.Println("adress:", pointer) // адрес ячейки памяти

	process(pointer)

	fmt.Println("value:", *pointer) // 100, без изменений
	fmt.Println("adress:", pointer) // адрес ячейки памяти, без изменений
}

/*
Чтобы изменить значение или адрес исходного указателя из функции, нужно было бы:
Либо вернуть новый указатель: func process(temp *int32) *int32 { ... return &value2 }
Либо передать указатель на указатель: func process(temp **int32) { ... *temp = &value2 }
Это хороший пример для понимания того, как в Go передаются параметры - всегда по значению, даже если это указатели.
*/
