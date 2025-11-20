// Merge каналов, паттерн Fan-in
// Написать ф-ию, которая мерджит все каналы и возвращает один канал

package main

import (
	"fmt"
	"sync"
	"time"
)

func merge(inChs ...chan int) chan int {
	out := make(chan int)
	var wg sync.WaitGroup
	for _, ch := range inChs {
		if ch == nil {
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			for v := range ch {
				out <- v
			}
		}()
	}

	go func() {
		wg.Wait()
		close(out)
	}()

	return out
}

func main() {
	// Создаём три входных канала
	ch1 := make(chan int)
	ch2 := make(chan int)
	ch3 := make(chan int)

	// Запускаем горутины для заполнения каналов
	go func() {
		for i := 1; i <= 3; i++ {
			ch1 <- i * 10                      // Отправляем 10, 20, 30
			time.Sleep(100 * time.Millisecond) // Имитация работы
		}
		close(ch1)
	}()

	go func() {
		for i := 1; i <= 3; i++ {
			ch2 <- i * 100                    // Отправляем 100, 200, 300
			time.Sleep(50 * time.Millisecond) // Имитация работы
		}
		close(ch2)
	}()

	go func() {
		for i := 1; i <= 3; i++ {
			ch3 <- i * 1000                    // Отправляем 1000, 2000, 3000
			time.Sleep(150 * time.Millisecond) // Имитация работы
		}
		close(ch3)
	}()

	// Объединяем каналы
	merged := merge(ch1, ch2, ch3)

	// Читаем данные из объединённого канала
	for v := range merged {
		fmt.Println("Получено:", v)
	}

	fmt.Println("Все данные обработаны")
}
