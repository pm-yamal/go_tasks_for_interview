/* реализовать ф-ию, которая мерджит все каналы и возвращает один
func fanin(chans ...<-chan int) <-chan int {}
*/

package main

import "sync"

func fanin(chans ...<-chan int) <-chan int {
	result := make(chan int)
	wg := sync.WaitGroup{}
	go func() {
		for _, ch := range chans {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for val := range ch {
					result <- val
				}
			}()
		}
		wg.Wait()
		close(result)
	}()

	return result
}
