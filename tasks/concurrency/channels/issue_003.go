// Что выведет код

package main

import "fmt"

func produce() chan int {
	ch := make(chan int)
	go func() {
		for i := 0; i <= 10; i++ {
			ch <- i
		}
		close(ch)
	}()
	return ch
}

func sq(in chan int) chan int {
	out := make(chan int)
	go func() {
		for num := range in {
			out <- num * num
		}
		close(out)
	}()
	return out
}

func main() {
	inCh := produce()
	outCh := sq(inCh)

	for v := range outCh {
		fmt.Println(v) // 0 1 4 9 16 25
	}
}
