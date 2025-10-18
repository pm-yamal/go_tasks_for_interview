// Что выведет код

package main

import "fmt"

func mod(a []int) { // [1 2 3 4], len=4, cap=4
	a = append(a, 125) // [1 2 3 4 125], len=5, cap=8, создается новый массив
	for i, _ := range a {
		a[i] = 5 // [5 5 5 5 5], len=5, cap=8
	}
	fmt.Println(a, len(a), cap(a)) // [5 5 5 5 5], 5, 8
}

func main() {
	sl := []int{1, 2, 3, 4}           // len=4, cap=4
	mod(sl)                           // [1 2 3 4], len=4, cap=4
	fmt.Println(sl, len(sl), cap(sl)) // [1 2 3 4], 4, 4
}
