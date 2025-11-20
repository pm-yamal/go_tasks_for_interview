// Что выведет код

package main

import "fmt"

func main() {
	type trigram []byte
	a := []trigram{{'a', 'b', 'c'}} // [{97, 98, 99}], len=1, cap=1
	fmt.Println(a, a[0])            // [{97, 98, 99}], [97, 98, 99]
}

// Создается срез a типа []trigram. В нем один элемент, и этот элемент — массив байтов [3]byte{'a', 'b', 'c'}
