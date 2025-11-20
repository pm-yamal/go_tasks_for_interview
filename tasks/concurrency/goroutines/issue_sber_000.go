// Что выведет код

package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		time.Sleep(time.Second * 2)
		fmt.Println("1") // 1
		wg.Done()
	}()
	wg.Wait() //

	go func() {
		fmt.Println("2") // не успеет вывестись
	}()

	fmt.Println("3") // 3
}

// Порядок вывода: 1, 3. Цифра 2 не выведется, горутина не успеет выполниться до закрытия main горутины.
