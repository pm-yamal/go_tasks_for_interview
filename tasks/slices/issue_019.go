package main

import "fmt"

func main() {
	s := []int{10, 20, 30, 40}     // len=4, cap=4
	s = append(s[:2], s[3:]...)    // [10 20] len=2, cap=4; [40] len=1, cap=1
	fmt.Println(s, len(s), cap(s)) // [10 20 40] len=3, cap=4
}

// Происходит объединение 2-х слайсов и ограничение области видимости объединенных слайсов над базовым массивом.
