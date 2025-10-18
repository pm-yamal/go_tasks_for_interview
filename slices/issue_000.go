// Как увеличивается емкость (cap) в зависимости от длины (len)
package main

import "fmt"

func main() {
	slice := make([]int, 0) // len=0, cap=4
	fmt.Println(len(slice), cap(slice))

	slice = append(slice, 1) // len=1, cap=1
	fmt.Println(len(slice), cap(slice))

	slice = append(slice, 1) // len=2, cap=2
	fmt.Println(len(slice), cap(slice))

	slice = append(slice, 1) // len=3, cap=4
	fmt.Println(len(slice), cap(slice))

	slice = append(slice, 1) // len=4, cap=4
	fmt.Println(len(slice), cap(slice))

	slice = append(slice, 1) // len=5, cap=8
	fmt.Println(len(slice), cap(slice))

	slice = append(slice, 6, 7, 8, 9) // len=9, cap=16
	fmt.Println(len(slice), cap(slice))

	slice = append(slice, 10, 11, 12, 13, 14, 15, 16, 17) // len=16, cap=32
	fmt.Println(len(slice), cap(slice))
}

/*
Каждый раз, когда cap увеличивается, т.е. когда len > cap - под капотом создается новый массив
и slice начинает указывать на новый массив, т.е. slice уже указывает на разные массивы
*/
