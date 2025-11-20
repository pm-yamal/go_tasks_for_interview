// Что выведет код

package main

import "fmt"

func changePointer(p *int) { // 5
	v := 3
	p = &v // 3 локально
}

func main() {
	v := 5
	p := &v
	fmt.Println(*p) // 5

	changePointer(p)
	fmt.Println(*p) // 5
}
