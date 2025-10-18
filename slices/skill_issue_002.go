// Что выведет код

package main

import "fmt"

func main() {
	a := []int{10, 20, 30} // len=3, cap=3, arr1

	fmt.Println("cap(a) =", cap(a)) // 3

	b := append(a, 4) // [10 20 30 4], len=4, cap=6, arr2
	c := append(a, 5) // [10 20 30 5], len=4, cap=6, arr3

	c[1] = 0 // [10 0 30 5]

	fmt.Println("a = ", a) // [10 20 30], arr1
	fmt.Println("b = ", b) // [10 20 30 4], arr2
	fmt.Println("c = ", c) // [10 0 30 5], arr3
}
