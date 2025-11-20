// Что выведет код

package main

import "fmt"

func main() {
	a := 1
	for a := 0; a < 10; {
		fmt.Println(a)
		a++
	}
	fmt.Println(a) // 1
}

/*
Переменная "а" в main и внутри цикла for это две разные переменные.
Переменная внутри цикла затеняет переменную в main.
*/
