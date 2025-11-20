/* Исправить код
package main
import "fmt"
func main() {
	var m map[string]int
	m["B"] = 2
	m["A"] = 1
	m["C"] = 3
	fmt.Println(m)
}
*/

package main

import "fmt"

func main() {
	m := make(map[string]int)

	m["B"] = 2
	m["A"] = 1
	m["C"] = 3

	fmt.Println(m) // map[A:1 B:2 C:3]
}

/*
1. Запись в неинициализированную мапу приведет к panic: assignment to entry in nil map.
2. Обход мапы не гарантирован, но fmt.Println при выводе сортирует ключи по возрастанию.
*/
