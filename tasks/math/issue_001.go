// Что выведет

package main

import (
	"fmt"
	"math"
)

func main() {
	i := int32(math.Pow(2, 64)) - 1
	fmt.Println(i) // При вычитании 1 из переполненного int32 приводит к переполнению в обратную сторону, выведет: 2 147 483 647
}
