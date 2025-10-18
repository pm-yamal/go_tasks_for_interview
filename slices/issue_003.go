// Что выведет код?
package main

import "fmt"

func main() {
	var foo []int         // nil, len=0, cap=0
	var bar []int         // nil, len=0, cap=0
	foo = append(foo, 1)  // [1], len=1, cap=1
	foo = append(foo, 2)  // [1 2], len=2, cap=2
	foo = append(foo, 3)  // [1 2 3], len=3, cap=4
	bar = append(foo, 4)  // [1 2 3 4], len=4, cap=4
	foo = append(foo, 5)  // [1 2 3 5], len=4, cap=4
	fmt.Println(foo, bar) // [1 2 3 5] [1 2 3 5]
}

/*
foo = append(foo, 5) - добавляем 5 в foo. Так как foo и bar разделяют один и тот же базовый массив,
и у foo cap=4, то len=4, эта операция затронет и bar. Важно отметить, что элемент 5 в foo перезапишет элемент 4 в bar,
так как они указывают на одну и ту же область памяти.
*/
