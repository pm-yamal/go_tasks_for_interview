// Что выведет код

package main

import "fmt"

func dump(name string, s []int) {
	fmt.Printf("%s: %v  len=%d cap=%d\n", name, s, len(s), cap(s))
	// 1. "s0", [0 1 2 3 4 5], len=6, cap=6
	// 2. "s1", [0 1 2 3 4 5], len=6, cap=6
	// 3. "v1", [0 11 2 3 4 5], len=6, cap=6
	// 4. "s2", [0 1 2 3 4 5], len=6, cap=6
	// 5. "v2", [0 11 22 3 4 5 6], len=7, cap=12
}

func main() {
	s := []int{0, 1, 2, 3, 4, 5} // len=6, cap=6
	dump("s0", s)                // s=[0 1 2 3 4 5], len=6, cap=6

	v := append(s, []int{}...) // v=[0 1 2 3 4 5], len=6, cap=6, здесь v это копия s, но указывает уже на новый массив
	v[1] = 11                  // v=[0 11 2 3 4 5], len=6, cap=6
	dump("s1", s)              // s=[0 1 2 3 4 5], len=6, cap=6
	dump("v1", v)              // v=[0 11 2 3 4 5], len=6, cap=6

	v = append(v, 6) // v=[0 11 2 3 4 5 6], len=7, cap=12, v указывает на новый массив
	v[2] = 22        // v=[0 11 22 3 4 5 6], len=7, cap=12
	dump("s2", s)    // s=[0 1 2 3 4 5], len=6, cap=6
	dump("v2", v)    // v=[0 11 22 3 4 5 6], len=7, cap=12
}

/* v := append(s, []int{}...)
Это паттерн, который часто используется в Go для создания истинной копии слайса,
а не просто нового указателя на тот же массив.
*/
