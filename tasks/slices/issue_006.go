// Что выведет код

package main

import "fmt"

func main() {
	a := [...]int{1, 2, 3, 4, 5} // len=5, у массива нет cap
	s := a[1:2]                  // [2], len=1, cap=4
	s = append(s, 9)             // [2 9], len=2, cap=4
	s = append(s, 8)             // [2 9 8], len=3, cap=4
	s = append(s, 7)             // [2 9 8 7], len=4, cap=4
	fmt.Println(a)               // [1 2 9 8 7]
	s = append(s, 6)             // [2 9 8 7 6], len=5, cap=8
	fmt.Println(a)               // [1 2 9 8 7]
	s[0] = 0                     // [0 9 8 7 6]
	s[1] = 0                     // [0 0 8 7 6]
	fmt.Println(a)               // [1 2 9 8 7]
	fmt.Println(s)               // [0 0 8 7 6]
}
