/* Исправить код
package main
import "fmt"
func main() {
	var m map[string]int
	for _, word := range []string{"hello", "world", "from", "the", "best", "language", "in", "the", "world"} {
		m[word]++
	}
	for k, v := range m {
		fmt.Println(k, v)
	}
}
*/

package main

import "fmt"

func main() {
	m := make(map[string]int)
	for _, word := range []string{"hello", "world", "from", "the", "best", "language", "in", "the", "world"} {
		m[word]++
	}
	for k, v := range m {
		fmt.Println(k, v)
	}
}

/*
1. Запись в неинициализированную мапу дает panic: assignment to entry in nil map
2. После инициализации ключи останутся уникальными, а значения будут инкрементированы от нуля:
	best 1
	language 1
	in 1
	hello 1
	world 2
*/
