/* Что выведет код? Как исправить?

package main
import "fmt"

	func main() {
		ch := make(chan int, 5)
		for i := 0; i <= 5; i++ {
			ch <- i
		}
		for true {
			fmt.Println(<-ch)
		}
	}

Буфер на 5 значений, но цикл на 6: бесконечным циклом будут вычитаны все значения, но т.к.
канал не закрыт будет deadlock, т.е. бесконечная операция чтения заблокирует канал, т.к. в него больше никто не пишет.
*/

// Решение: использовать горутину, закрыть канал, использовать range для чтения
package main

import "fmt"

func main() {
	ch := make(chan int, 5)

	go func() {
		for i := 0; i <= 5; i++ {
			ch <- i
		}
		close(ch)
	}()

	for range 6 {
		fmt.Println(<-ch)
	}
}
