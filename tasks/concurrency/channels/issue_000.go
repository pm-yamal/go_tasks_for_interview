// Что выведет код

package main

import (
	"fmt"
	"sync"
)

func main() {
	wg := sync.WaitGroup{}
	wg.Add(3)

	go func() {
		defer wg.Done()
		for _, val := range []int{1, 4, 7} {
			fmt.Println(val)

		}
	}()

	go func() {
		defer wg.Done()
		for _, val := range []int{2, 5, 8} {
			fmt.Println(val)
		}
	}()

	go func() {
		defer wg.Done()
		for _, val := range []int{3, 6, 9} {
			fmt.Println(val)
		}
	}()
	wg.Wait()
}
