// Что выведет код

package main

import "fmt"

func main() {
	a := []int{10, 11, 12, 13, 14} // len=5, cap=5
	b := a[1:2]                    // [11], len=1, cap=4
	b = append(b, 3)               // [11 3], len=2, cap=4
	b[0] = 100                     // [100 3], len=2, cap=4
	fmt.Print(a, b)                // [10 100 3 13 14], [100 3]
}
