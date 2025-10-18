// Что выведет код

package main

import "fmt"

func main() {
	a := 2
	b := 4
	result1 := a << b

	c := 3
	d := 5
	result2 := c << d

	fmt.Println(result1, result2) // 32, 96
}

/*
Побитовый сдвиг вправо:
result1: 2 * 2^4 = 2 * 16 = 32
result3: 3 * 2^5 = 3 * 32 = 96
*/
