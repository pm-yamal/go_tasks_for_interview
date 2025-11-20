/* Что выведет код? Как исправить?

package main
import "fmt"
func main() {
	counter := 0
	for i := 0; i < 1000; i++ {
		go func() {
			counter++
		}()
	}
	fmt.Println(counter) // Каждый раз выводится рандомное число меньше 1000, а нужно точно подсчитать
}
*/

// Вариант №1. Сначала синхронизировать, затем использовать атомарные операции из пакета atomic
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

func main() {
	var counter int64
	wg := sync.WaitGroup{}
	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			atomic.AddInt64(&counter, 1)
		}()
	}
	wg.Wait()
	fmt.Println(counter)
}
