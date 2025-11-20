// Что выведет код

package main

import "fmt"

func appendingSlice(slice []int) { // [0], len=1, cap=5
	slice = append(slice, 1) // [0 1], len=2, cap=5, но базовый массив становится [0 1 0 0 0]
}
func main() {
	slice := make([]int, 3, 5) // [0 0 0], len=3, cap=5
	appendingSlice(slice[:1])  // [0], len=1, cap=5
	fmt.Println(slice)         // [0 0 0], len=3, cap=5
}

/*
Операция append в appendingSlice изменяет базовый массив, добавляя 1 на позицию с индексом 1.
Поскольку slice в main ссылается на тот же базовый массив и имеет длину 3, он видит это изменение:
второй элемент (индекс 1) теперь равен 1. Итоговый срез slice в main становится [0 1 0].
*/
