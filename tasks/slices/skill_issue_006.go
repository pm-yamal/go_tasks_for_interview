// Что выведет код

package main

import "fmt"

func main() {
	a := []int{10, 20, 30, 40, 50} // len=5, cap=5, arr1
	b := a[2:4]                    // [30 40], len=2, cap=3, arr1
	c := append(b, 10)             // [30 40 10], len=3, cap=3, arr1
	c[1] = 55                      // [30 55 10]

	fmt.Println(a) // [10 20 30 55 10], arr1
	fmt.Println(b) // [30 55], arr1
	fmt.Println(c) // [30 55 10], arr1
}
