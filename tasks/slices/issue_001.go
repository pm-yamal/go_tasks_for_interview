// Как увеличивается емкость (cap) в зависимости от длины (len)
package main

import "fmt"

func main() {
	slice := []int{10, 20, 30, 40, 50} // len=5, cap=5
	fmt.Println(len(slice), cap(slice))

	slice1 := slice[:1] // [10] len=1, cap=5
	fmt.Println(slice1, len(slice1), cap(slice1))

	slice2 := slice[1:] // [20 30 40 50] len=4, cap=5
	fmt.Println(slice2, len(slice2), cap(slice))

	slice1[0] = 101 // [101] len=1, cap=5
	fmt.Println(slice1, len(slice1), cap(slice))

	fmt.Println(slice) // [101 20 30 40 50]
}

/*
Пока len <= cap, т.е. пока не создался новый массив, все слайсы указывают на одну и туже область памяти,
т.е. указывают на один и тот же массив и изменения в любом из этих слайсов приведут
к изменениям во всех.
*/
