// Что выведет код

package main

import "fmt"

func main() {
	s := "test"
	fmt.Println(s[0])
	s[0] = "R"
	fmt.Println(s) // Выведет ошибку, т.к. нельзя обратиться напрямую к букве в слове, строка это массив байт
}
