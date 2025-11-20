// Что выведет код

package main

import "fmt"

func appendSlice(slice []string) { // ["", "", ""], len=3, cap=4
	slice = append(slice, "privet") // ["", "", "", "privet"], len=4, cap=4 (локально)
}
func mutateSlice(slice []string) { // ["", "", ""], len=3, cap=4
	slice[0] = "Marat" // ["Marat", "", ""], len=3, cap=4
}
func main() {
	slice := make([]string, 3, 4) // ["", "", ""], len=3, cap=4
	fmt.Println(slice)            // ["", "", ""], len=3, cap=4

	appendSlice(slice) // ["", "", ""], len=3, cap=4
	fmt.Println(slice) // ["", "", ""], len=3, cap=4

	mutateSlice(slice) // ["", "", ""], len=3, cap=4
	fmt.Println(slice) // ["Marat", "", ""], len=3, cap=4
}

/*
Операция append создает новый слайс с добавленным элементом, но поскольку он не возвращается его из функции,
изменения не отражаются на оригинальном слайсе в main.
Длина slice в main остается len=3, так как изменение длины в appendSlice происходит только локально.
Срез slice в main не видит элемент "privet", так как он находится за пределами длины (len=3).
Правильное состояние: ["", "", ""], len=3, cap=4.
Элемент "privet" все же будет добавлен в базовый массив, но для его вывода необходимо вызывать - slice[:4]
*/
