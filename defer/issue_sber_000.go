// Что выведет код

package main

import "fmt"

func main() {
	i := 0
	defer fmt.Println(i) //  выведет 0
	i++
	return
}

/*
defer fmt.Println(i) откладывает вызов fmt.Println(i) до завершения функции,
но значения всех аргументов вычисляются в момент записи defer, а не в момент выполнения.
На момент defer fmt.Println(i) → i == 0, и это значение сохраняется.
Позже i++, но defer уже "запомнил" 0.
*/
