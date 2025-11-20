// Что выведет код?

package main

import (
	"fmt"
	"sync"
)

var cnt int
var lock sync.Mutex

func increment(wg *sync.WaitGroup) {
	defer wg.Done()
	for i := 0; i < 100; i++ {
		lock.Lock()
		temp := cnt
		temp++
		cnt = temp
		lock.Unlock()
	}
}

func main() {
	var wg sync.WaitGroup

	for i := 1; i <= 5; i++ {
		wg.Add(1)
		go increment(&wg)
	}

	wg.Wait()
	fmt.Println(cnt) // 500
}

// В цикле запускаются 5 горутин, каждая из которых инкрементит счетчик до 100
