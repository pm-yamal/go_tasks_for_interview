// Исправить код

package main

import "fmt"

func changePointer1(p *int) { // 5
	v := 3
	*p = v // 3
}

func main() {
	v := 5
	p := &v
	fmt.Println(*p) // 5

	changePointer1(p)
	fmt.Println(*p) // 3
}
