// Что выведет код

package main

import "fmt"

func main() {
	if true { // if true всегда истинно, поэтому блок будет выполнен
		defer fmt.Println(1) // 1
	}
	defer fmt.Println(2) // 2
}

// Порядок вывода 2 1
