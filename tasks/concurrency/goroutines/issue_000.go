/* Что выведет код? Как исправить?

package main
import "fmt"
func main() {
	for i := 0; i < 10; i++ {
		go func() {
			fmt.Println(i)
		}()
	}
}

Ничего не выведется - main, главная горутина завершится раньше, чем запустится горутина в цикле.
*/

// Решение: использовать WaitGroup
package main

import (
	"fmt"
	"sync"
)

func main() {
	wg := &sync.WaitGroup{}

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			fmt.Println(i)
		}()
	}
	wg.Wait()
}

// Выведет все числа от 0..9 в недетерминированном порядке
