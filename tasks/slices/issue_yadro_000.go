// Арифметический вопрос: в пустой слайс последовательно добавили 10 элементов. Какие у него len и cap?

package main

import "fmt"

func main() {
	s := make([]int, 0)
	fmt.Printf("len %d\tcap %d\n", len(s), cap(s)) // len=0, cap=0
	for i := 0; i < 10; i++ {
		s = append(s, i)
	}
	fmt.Printf("len %d\tcap %d\n", len(s), cap(s)) // len=10, cap=16
	return
}

/*
i = 0, len=1, cap=1
i = 1, len=2, cap=2
i = 2, len=3, cap=4
i = 3, len=4, cap=4
i = 4, len=5, cap=8
i = 5, len=6, cap=8
i = 6, len=7, cap=8
i = 7, len=8, cap=8
i = 8, len=9, cap=16
i = 9, len=10, cap=16
*/
