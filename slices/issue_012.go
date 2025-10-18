// Что выведет код

package main

import "fmt"

func appending(slice []int) { // [0 0 0], len=3, cap=4
	slice = append(slice, 1) // [0 0 0 1], len=4, cap=4, локально в функции
}
func main() {
	slice := make([]int, 3, 4) // [0 0 0], len=3, cap=4
	appending(slice)           // [0 0 0]
	fmt.Println(slice)         // [0 0 0], len=3, cap=4
}

/*
Операция append в appending изменяет базовый массив, но изменение структуры среза (увеличение длины до 4)
остается локальным для функции appending, так как срез в Go передается по значению
(копируется структура среза, а не базовый массив).
len - это область видимости слайса над массивом.
*/
