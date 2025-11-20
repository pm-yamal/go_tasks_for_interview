/* Что выедет код? Как исправить?

package main
import "fmt"
func main() {
	for i := 0; i < 100; i++ {
		go func() {
			fmt.Println(i)
		}()
	}
}
Выведется произвольное кол-во цифр до того как main горутина завершит работу, а может и не выведется.
Причина - горутины не синхронизированы.
*/

package main

import (
	"fmt"
	"sync"
)

// Для Go версии после 1.22
func main() {
	wg := sync.WaitGroup{}
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			fmt.Println(i)
		}()
	}
	wg.Wait()
}

/* Для Go версии до 1.22

func main() {
	wg := sync.WaitGroup{}
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			fmt.Println(i)
		}(i)
	}
	wg.Wait()
}
*/
