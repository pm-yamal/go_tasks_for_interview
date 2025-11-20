// Ревью кода

package main

import (
	"fmt"
	"time"
)

var n = map[string]int{"a": 1}

func read() {
	for {
		fmt.Println(n["a"])
	}
}

func write() {
	for {
		n["a"] = 2
	}
}

func main() {
	go read()
	time.Sleep(1 * time.Second)
	go write()
	time.Sleep(1 * time.Second)
}
