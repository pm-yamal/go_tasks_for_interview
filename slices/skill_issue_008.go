// Что выведет код

package main

import "fmt"

func modify(s []int, n int) { // s1=[1 2 0]; s2=[999 2]
	s = append(s, n) // s1=[1 2 55], len=3, cap=5, arr1; s2=[999 2 66], len=3, cap=5
	s[0] = 999       // [999 2 55], len=3, cap=5, arr1; при этом s2=[999 2]
}

func main() {
	s1 := make([]int, 3, 5) // [0 0 0], len=3, cap=5, arr1
	s2 := s1[:2]            // [0 0], len=2, cap=5, arr1

	s1[0] = 1 // [1 0 0], len=3, cap=5, arr1; при этом s2=[0 1]
	s2[1] = 2 // [1 2], len=2, cap=5, arr1; при этом s1=[1 2 0]

	modify(s1, 55) //
	modify(s2, 66)

	fmt.Println("s1:", s1)                              // [999 2 66]
	fmt.Println("s2:", s2)                              // [999 2]
	fmt.Println("s1 cap:", cap(s1), "s2 cap:", cap(s2)) // 5 5
}

/*
Область видимости и s1 и s2 после append в ф-ии увеличилась, но вне функции осталась прежней,
т.е. при увеличении len у s1 и s2 внутри ф-ии, снаружи len у этих слайсов осталась прежней.
*/
