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

// Вариант №2. Сначала синхронизировать, затем использовать mutex
package main

import (
	"fmt"
	"sync"
)

func main() {
	counter := 0
	wg := sync.WaitGroup{}
	mu := sync.Mutex{}
	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()

			mu.Lock()
			counter++
			mu.Unlock()
		}()
	}
	wg.Wait()
	fmt.Println(counter)
}
