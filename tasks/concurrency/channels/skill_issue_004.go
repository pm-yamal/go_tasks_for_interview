// Что выведет код

package main

import "fmt"

func main() {
	ch := make(chan int, 1)

	for i := 0; i < 5; i++ {
		select {
		case val := <-ch:
			fmt.Println(val) // 0 2
		case ch <- i:
		}
	}
}

/*
Выедет 0 2. Канал буферизированный.
В одном канале и читаем и пишем: операции записи в канал и чтения из канала блокирующие.
*/
