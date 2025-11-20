// Что выведет код

package main

import "fmt"

func mut(slice []int) { // [0 0 0 0], len=4, cap=4
	slice[0] = 999 // [999 0 0 0], len=4, cap=4
}

func main() {
	slice := make([]int, 4) // [0 0 0 0], len=4, cap=4
	mut(slice)
	fmt.Println(slice) // [999 0 0 0], len=4, cap=4
}
