/* Исправить код
package main
import "fmt"
func main() {
	s := "test"
	fmt.Println(s[0])
	s[0] = "R"
	fmt.Println(s) // Выведет ошибку, т.к. нельзя обратиться напрямую к букве в слове, строка это массив байт
}
*/

package main

import "fmt"

func main() {
	s := "test"
	slice := []rune(s) // Переводим строку в срез рун
	fmt.Println(slice) // [116 101 115 116]

	slice[0] = 'R'             // Меняем первый символ на R
	fmt.Println(string(slice)) // Выводим Rest, собирая строку из среза рун
}
