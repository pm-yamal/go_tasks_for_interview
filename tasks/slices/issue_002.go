// Что выведет код?
package main

import "fmt"

func main() {
	s := []int{1, 2, 3}          // len=3, cap=3
	s1 := append([]int{s[0]}, 5) // len=2, cap=3
	fmt.Println(s, s1)           // [1 2 3] [1 5]
}
