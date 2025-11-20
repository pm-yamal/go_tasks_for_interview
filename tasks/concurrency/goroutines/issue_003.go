/* Что выведет код и почему? Как исправить?

package main
import (
	"fmt"
	"sync"
)
var counter int
func inc(wg *sync.WaitGroup) {
	defer wg.Done()
	for i := 0; i < 10_000; i++ {
		counter++
	}
}
func main() {
	var wg sync.WaitGroup
	wg.Add(2)
	go inc(&wg)
	go inc(&wg)
	wg.Wait()
	fmt.Println(counter)
}

Будет выведено случайное число вплоть до 20_000, ввиду race condition (гонки данных): не детерминированного обращения
2-х горутин к области памяти, где содержится переменная counter.
Каждая из горутин будет менять счетчик и каждый раз записывать в переменную свои данные.
*/

// Решение: использовать mutex

package main

import (
	"fmt"
	"sync"
)

var counter int

func inc(wg *sync.WaitGroup, mu *sync.Mutex) {
	defer wg.Done()

	for i := 0; i < 10_000; i++ {
		mu.Lock()
		counter++
		mu.Unlock()
	}
}

func main() {
	var wg sync.WaitGroup
	wg.Add(2)
	var mu sync.Mutex

	go inc(&wg, &mu)
	go inc(&wg, &mu)

	wg.Wait()

	fmt.Println(counter)
}
