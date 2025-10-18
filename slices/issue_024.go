// Что выедет код

package main

import "fmt"

func screen(nums []int, pos, num int) []int {
	pref := nums[:pos]

	post := nums[pos:]
	pref = append(pref, num)

	return append(pref, post...)
}

func main() {
	fmt.Println(screen([]int{1, 2, 3, 4, 5}, 2, 10))
}
