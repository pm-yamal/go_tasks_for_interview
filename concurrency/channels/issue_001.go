// Исправить код

package main

import (
	"fmt"
	"sync"
)

func main() {
	wg := sync.WaitGroup{}
	wg.Add(3)

	ch1 := make(chan int)
	ch2 := make(chan int)
	ch3 := make(chan int, 1) // буферизированный канал, чтобы избежать deadlock

	go func() {
		defer wg.Done()
		for _, val := range []int{1, 4, 7} {
			<-ch3
			fmt.Println(val)
			ch1 <- val
		}
	}()

	go func() {
		defer wg.Done()
		for _, val := range []int{2, 5, 8} {
			<-ch1
			fmt.Println(val)
			ch2 <- val
		}
	}()

	go func() {
		defer wg.Done()
		for _, val := range []int{3, 6, 9} {
			<-ch2
			fmt.Println(val)
			ch3 <- val
		}
	}()

	ch3 <- 0
	wg.Wait()

	close(ch1)
	close(ch2)
	close(ch3)
}
