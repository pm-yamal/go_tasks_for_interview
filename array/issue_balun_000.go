// Что выведет код

package main

import (
	"fmt"
	"unsafe"
)

func main() {
	values := [...]int{100, 200, 300}
	for i, val := range values {
		val += 50
		fmt.Println("#1:", unsafe.Pointer(&val), "#2:", unsafe.Pointer(&values[i]))
	}
	fmt.Println("values:", values)
}

/*
Выедет разные адреса, т.к. в цикл передается копия values
Массив values останется неизменным

#1: 0xc00000a0d8 #2: 0xc0000160c0
#1: 0xc00000a0f8 #2: 0xc0000160c8
#1: 0xc00000a120 #2: 0xc0000160d0
values: [100 200 300]
*/
