/* Исправить код

package main
import "fmt"
func getBytes(start, end int) []byte {
	arr := [99999]byte{}
	slice := arr[start:end]
	return slice
}
func main() {
	s := getBytes(10, 20)
	fmt.Println(s, len(s), cap(s))
}

*/

package main

import "fmt"

func getBytes(start, end int) []byte {
	arr := [99999]byte{}

	slice := make([]byte, end-start)
	copy(slice, arr[start:end])

	return slice
}

func main() {
	s := getBytes(10, 20)

	fmt.Println(s, len(s), cap(s))
}

/*
Чтобы снизить нагрузку на GC и не ссылаться на слишкой большой подлежащий массив, сначала выделяем пустой слайс,
а затем копируем в него нужное кол-во эл-ов
*/
