// Что выведет код

package main

import "fmt"

func main() {
	tmp := 101
	fmt.Println(tmp) // 101
	defer func() {
		fmt.Println(tmp) // 202, т.к. берется текущее значение tmp
	}() // аргументов нет, используется замыкание
	tmp = 202
	return
}

// Порядок вывода: 101 202
