// Что выведет код

package main

import "fmt"

func main() {
	a := []int{} // len=0, cap=0, arr1

	for i := range 3 {
		a = append(a, i+1)
	}

	// i = 0: [1], len=1, cap=1, arr2
	// i = 1: [1 2], len=2, cap=2, arr3
	// i = 2: [1 2 3] len=3, cap=4, arr4

	fmt.Println("a = ", cap(a)) // 4

	b := append(a, 4) // [1 2 3 4], len=4, cap=4, arr4
	c := append(b, 5) // [1 2 3 4 5], len=5, cap=8, arr5

	c[1] = 0 // [1 0 3 4 5]

	fmt.Println("a = ", a) // [1 2 3], arr4
	fmt.Println("b = ", b) // [1 2 3 4], arr4
	fmt.Println("c = ", c) // [1 0 3 4 5], arr5
}
