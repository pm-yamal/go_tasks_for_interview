// Что выведет код

package main

import "fmt"

func main() {
	ch := make(chan struct{})
	ch <- struct{}{}

	go func() {
		<-ch
		fmt.Println("done")
	}()
}
