// Что выведет код

package main

import "fmt"

func main() {
	slice := make([]int, 3, 4) // [0 0 0], len=3, cap=4
	fmt.Println(slice)         // [0 0 0]

	test := slice[:1:2]                     // [0], len=1, cap=2
	fmt.Println(len(test), cap(test), test) // 1 2 [0]

	test = append(test, 101)                // [0 101], len=2, cap=2
	fmt.Println(len(test), cap(test), test) // 2 2 [0 101]
	fmt.Println(slice)                      // [0 101 0], len=3, cap=4

	test = append(test, 102)                // [0 101 102], len=3, cap=4, создается новый массив
	fmt.Println(len(test), cap(test), test) // 3 4 [0 101 102]
	fmt.Println(slice)                      // [0 101 0], len=3, cap=4
}

/*
При добавлении в test 102, len > cap, т.е. выход за [:1:2], поэтому создался новый массив,
уже не влияющий на slice.
*/
