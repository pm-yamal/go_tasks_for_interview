/* Что выведет код? Как исправить?

package main
import "fmt"

func spawnMessages(n int) chan string {
	ch := make(chan string, 1)
	for i := 0; i < n; i++ {
		ch <- fmt.Sprintf("mas %d", i+1)
	}
	return ch
}

func main() {
	n := 10
	for msg := range spawnMessages(n) {
		fmt.Println("received", msg)
	}
}

Выведет deadlock: данные в канал записываются без горутины и канал не закрывается со стороны писателя
*/

// Решение №1: обернуть цикл в горутину и закрыть канал
package main

import "fmt"

func spawnMessages(n int) chan string {
	ch := make(chan string, 1)
	go func() {
		for i := 0; i < n; i++ {
			ch <- fmt.Sprintf("msg %d", i+1) // на следующей итерации после заполнения буфера 1 канал заблокируется
		}
		close(ch)
	}()
	return ch
}

func main() {
	n := 10
	for msg := range spawnMessages(n) {
		fmt.Println("received", msg) // 1 2 3 4 5 6 7 8 9 10
	}
}
