/* Что выведет код? Как исправить?

package main
import (
	"fmt"
	"time"
)
func workers() <-chan int {
	ch := make(chan int)
	go func() {
		time.Sleep(1 * time.Second)
		close(ch)
	}()
	return ch
}
func main() {
	start := time.Now()
	_, _ = workers(), workers()
	fmt.Println(time.Since(start))
}

Код выполнится почти мгновенно, без задержки в 1 сек. Канал закрывается, а данные никем не вычитываются.
*/

// Решение: Последовательно считывать данные из канала <- workers()
package main

import (
	"fmt"
	"time"
)

func workers() <-chan int {
	ch := make(chan int)

	go func() {
		time.Sleep(1 * time.Second)
		close(ch)
	}()

	return ch
}

func main() {
	start := time.Now()
	_, _ = <-workers(), <-workers()

	fmt.Println(time.Since(start)) // 2 сек.
}
