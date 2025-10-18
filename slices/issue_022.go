// Что выведет код

package main

import "fmt"

func subis(is []int) []int { // передали [3]
	return append(is, 5) // [3 5], len=2, cap=2
}

func main() {
	is := []int{1, 2, 3, 4} // len=4, cap=4
	subis(is[2:3])          // [3], len=1, cap=2
	fmt.Println(is)         // [1 2 3 5]
}

// return здесь не играет никакой роли, т.к. cap хватает, то изменения в ф-ии приводят к изменению в базовом массиве.
