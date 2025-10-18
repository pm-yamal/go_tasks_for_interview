// Что выведет код

package main

import (
	"fmt"
	"math"
)

func main() {
	i := int32(math.Pow(2, 64))
	fmt.Println(i) // Переполнение int32, т.к. максимум это 2^32, поэтому выведет: -2 147 483 648
}
