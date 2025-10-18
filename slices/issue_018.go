// Что выведет код

package main

import "fmt"

func main() {
	mutate := func(a []int) { // [10 20 30 40], len=4, cap=4
		a[0] = 100          // [100 20 30 40], len=4, cap=4
		a = append(a, 1000) // [100 20 30 40 1000] len=5, cap=8
		fmt.Println(a)      // [0 20 30 40 1000]
	}

	a := []int{10, 20, 30, 40} // len=4, cap=4
	mutate(a)
	fmt.Println(a, len(a), cap(a)) // [100 20 30 40], 4, 4
}

// Внутри ф-ии при добавлении 1000 происходит выделение нового массива, т.к. len > cap
