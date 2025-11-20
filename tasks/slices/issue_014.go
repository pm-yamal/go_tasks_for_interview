// Что выведет код

package main

import "fmt"

func main() {
	slice := []int{10, 20, 30, 40, 50}                  // len=5, cap=5
	newSlice := slice[:1:3]                             // [10], len=1, cap=3
	newSlice = append(newSlice, 99)                     // [10 99], len=2, cap=3
	fmt.Println(newSlice, len(newSlice), cap(newSlice)) // [10 99], len=2, cap=3
	fmt.Println(slice)                                  // [10 99 30 40 50]
}
