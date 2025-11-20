// Что выведет код

package main

import "fmt"

const MAX = 5

func generate() []int {
	out := make([]int, 0, MAX) // len=0, cap=5
	for i := 1; i < MAX; i++ {
		out = append(out, i) // [1 2 3 4], len=4, cap=5
	}
	return out
}

func mutation(s []int) { // [1 2 3 4], len=4, cap=5
	s = append(s, -1) // [1 2 3 4 -1], len=5, cap=5
}

func main() {
	s := generate() // [1 2 3 4], len=4, cap=5
	mutation(s)
	fmt.Println(s[0:MAX]) // [1 2 3 4 -1], len=5, cap=5
}
