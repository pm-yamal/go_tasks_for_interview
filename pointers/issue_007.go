// Исправить код

package main

import "fmt"

func changePointer2() *int { // 5
	v := 3
	return &v // 3
}

func main() {
	v := 5
	p := &v
	fmt.Println(*p) // 5

	p = changePointer2()
	fmt.Println(*p) // 3
}
