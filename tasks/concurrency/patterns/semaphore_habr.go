package main

import (
	"log"
	"sync"
	"time"
)

// Semaphore - структура для управления кол-ом горутин
type Semaphore struct {
	semaCh chan struct{}
}

// newSemaphore - создание нового семафора с заданной максимальной емкостью
func newSemaphore(maxReq int) *Semaphore {
	return &Semaphore{
		semaCh: make(chan struct{}, maxReq),
	}
}

// Acquire - резервирование места в семафоре
func (s *Semaphore) Acquire() {
	s.semaCh <- struct{}{}
}

// Release - освобождение места в семафоре
func (s *Semaphore) Release() {
	<-s.semaCh
}

func main() {
	var wg sync.WaitGroup

	// Создание семафора, позволяющего работать только 2-м горутинам одновременно
	semaphore := newSemaphore(2)

	// Запуск 10 горутин
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(taskID int) {
			// По завершению работы горутины выполняется освобождение места и уменьшение счетчика горутин
			defer wg.Done()
			defer semaphore.Release()

			// Резервирование места перед началом работы
			semaphore.Acquire()

			// Симуляция работу горутин
			log.Printf("worker started %d", taskID)
			time.Sleep(1 * time.Second)
		}(i)
	}
	// Ожидание завершения работы всех горутин
	wg.Wait()
}
