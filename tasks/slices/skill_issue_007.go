// Что выведет код

package main

import "fmt"

func main() {
	s := make([]int, 0, 5) // len=0, cap=5, arr1
	s = append(s, 1, 2, 3) // [1 2 3] 0 0, len=3, cap=5, arr1

	subSlice := s[1:3]             // [2 3] 0 0, len=2, cap=4, arr1
	subSlice[0] = 99               // [99 3] 0 0, len=2, cap=4, arr1
	subSlice = append(subSlice, 4) // [99 3 4] 0, len=3, cap=4, arr1; при этом s=[1 99 3] 4 0

	s = append(s, 5, 6, 7) // [1 99 3 5 6 7] // len=6, cap=10, arr2

	subSlice[1] = 100 // [99 100 4], len=3, cap=4, arr1

	fmt.Println("s:", s)               // [1 99 3 5 6 7]
	fmt.Println("subSlice:", subSlice) // [99 100 4]
}
