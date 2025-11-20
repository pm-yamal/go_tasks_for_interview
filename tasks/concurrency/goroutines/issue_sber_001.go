// Сделать ревью кода, исправить ошибки

package main

import (
	"fmt"
	"time"
)

var m map[string]int

func main() {

	go f1()
	go f2()

	time.Sleep(time.Second * 100)

	fmt.Printf("print map = %v", m)
}

func f1() {
	for i := 0; i < 100000; i++ {
		m["f1"]++
	}
}

func f2() {
	for i := 0; i < 100000; i++ {
		m["f2"]++
	}
}
