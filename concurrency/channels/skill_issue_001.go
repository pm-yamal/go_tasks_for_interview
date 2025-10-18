/* Что выведет код. Как исправить?

package main
import "fmt"
func main() {
	ch := make(chan int)
	go func() {
		for i := 0; i < 100; i++ {
			ch <- i
		}
	}()
	for n := range ch {
		fmt.Println(n) // Будет deadlock: канал не закрыт, условие выхода из цикла range - закрытие канала.
	}
}
*/

package main

import "fmt"

func main() {
	ch := make(chan int)

	go func() {
		for i := 0; i < 100; i++ {
			ch <- i
		}
		close(ch)
	}()

	for n := range ch {
		fmt.Println(n) // 0..99 в детерминированном порядке
	}
}

// После закрытия канала range детерминировано выведет все числа. Закрывает канал тот, кто в него пишет.
