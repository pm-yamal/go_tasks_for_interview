/* Что выведет код? Как исправить?

package main
import "fmt"
func foo() {
	fmt.Println("Hello from foo")
}
func main() {
	go func() {
		fmt.Println("Hello from goroutine")
	}()
	go foo()
	fmt.Println("Hello from main") // Выведется только эта строка, а 2 горутины не успеют выполниться
}
*/

// Решение: синхронизация исполнения 2-х горутин через WaitGroup

package main

import (
	"fmt"
	"sync"
)

func foo(wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Println("Hello from foo")
}

func main() {
	wg := &sync.WaitGroup{}
	wg.Add(1)
	go func() {
		defer wg.Done()
		fmt.Println("Hello from goroutine")
	}()

	wg.Add(1)
	go foo(wg)

	wg.Wait()

	fmt.Println("Hello from main")
}

/* Код можно оптимизировать, добавив в счетчик сразу 2 горутины wg.Add(2)

func main() {
	wg := &sync.WaitGroup{}
	wg.Add(2) // Добавляем сразу 2

	go func() {
		defer wg.Done()
		fmt.Println("Hello from goroutine")
	}()

	go foo(wg)

	wg.Wait()
	fmt.Println("Hello from main")
}
*/
