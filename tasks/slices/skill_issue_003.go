// Что выведет код

package main

import "fmt"

func main() {
	a := []int{} // len=0, cap=0, arr1

	a = append(a, []int{10, 20, 30, 40, 50}...) // len=5, cap=6, arr2

	fmt.Println("cap(a) =", cap(a)) // 6

	b := append(a, 4) // [10 20 30 40 50 4], len=6, cap=6, arr2
	c := append(a, 5) // [10 20 30 40 50 5], len=6, cap=6, arr2

	c[1] = 0 // [10 0 30 40 50 5]

	fmt.Println("a = ", a) // [10 0 30 40 50], arr2
	fmt.Println("b = ", b) // [10 0 30 40 50 5], arr2
	fmt.Println("c = ", c) // [10 0 30 40 50 5], arr2
}

// Важно! При добавлении эл-ов слайса путем литерала при нечетном количестве эл-ов, cap увеличивается на +1 эл-нт
