// Что выведет код

package main

import "fmt"

func appendSlice1(slice []string) { // ["", "", ""], len=3, cap=3
	slice = append(slice, "privet") // ["", "", "", "privet"], len=4, cap=6, len>cap создается новый массив
}
func mutateSlice1(slice []string) { // ["", "", ""], len=3, cap=4
	slice[0] = "Marat" // ["Marat", "", ""], len=3, cap=4
}
func main() {
	slice := make([]string, 3, 4) // ["", "", ""], len=3, cap=4
	fmt.Println(slice)            // ["", "", ""], len=3, cap=4

	appendSlice1(slice[:3:3]) // ["", "", ""], len=3, cap=3
	fmt.Println(slice)        // ["", "", ""], len=3, cap=4

	mutateSlice1(slice) // ["", "", ""], len=3, cap=4
	fmt.Println(slice)  // ["Marat", "", ""], len=3, cap=4
}
