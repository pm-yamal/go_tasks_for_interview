// Что выведет код

package main

import "fmt"

func main() {
	a := []int{10, 20, 30, 40}
	b := make([]*int, len(a))
	for i, val := range a {
		b[i] = &val
	}
	fmt.Println(*b[0], *b[1])
}
