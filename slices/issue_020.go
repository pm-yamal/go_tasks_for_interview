// Что выведет код

package main

import "fmt"

func main() {
	a := []int{1, 2, 3, 4, 5} // len=5, cap=5
	b := a[:2]                // [1 2], len=2, cap=5
	b = append(b, 7)          // [1 2 7] // len=3, cap=5, изменяет базовый массив
	a[0] = 100                // [100 2 7 4 5] // len=5, cap=5, изменяет базовый массив
	fmt.Println(a)            // [100 2 7 4 5]
	fmt.Println(b)            // [100 2 7]
}
