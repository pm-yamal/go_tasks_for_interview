// Что выведет код

package main

import (
	"fmt"
	"sort"
)

func ap(arr []int) { // [3 4 1 2 5], len=5, cap=5
	arr = append(arr, 10) // [3 4 1 2 5 10], len=6, cap=10
}
func sr(arr []int) { // [3 4 1 2 5], len=5, cap=5
	sort.Ints(arr) // [1 2 3 4 5], len=5, cap=5
}

func main() {
	v := []int{3, 4, 1, 2, 5} // len=5, cap=5
	ap(v)                     // аргумент [3 4 1 2 5], len=5, cap=5
	sr(v)                     // аргумент [3 4 1 2 5], len=5, cap=5
	fmt.Println(v)            // [1 2 3 4 5], len=5, cap=5
}
