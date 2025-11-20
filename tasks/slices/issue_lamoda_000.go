// Что выведет код

package main

import "fmt"

func foo(src []int) { // [10], len=1, cap=3
	src = append(src, 5) // локально [10 5], len=2, cap=3, изменяет нижележащий массив: arr[1] = 5
}

func main() {
	arr := []int{10, 20, 30} // len=3, cap=3
	src := arr[:1]           // [10], len=1, cap=3

	foo(src)

	fmt.Println(src) // [10], len=1, cap=3
	fmt.Println(arr) // [10 5 30], len=3, cap=3
}
