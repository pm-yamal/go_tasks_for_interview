// Что выведет код

package main

import (
	"fmt"
	"math"
)

func main() {
	var signed int8 = math.MinInt8
	signed++ // переполнение, выедет -127

	var unsigned uint8 = math.MaxUint8
	unsigned++ // переполнение, выведет 0

	fmt.Println(signed)
	fmt.Println(unsigned)
}

/*
Если сразу задать инкремент, то компилятор выведет ошибку
var signed int8 = math.MaxInt8 + 1
var unsigned uint8 = math.MaxUint8 + 1
Чтобы отловить ошибку переполнения коде нужно, выполнять проверку if > math.MaxInt8, return 0
*/
