// Что выведет код

package main

import "fmt"

func main() {
	c := []string{"A", "B", "D", "E"} // len=4, cap=4
	b := c[1:2]                       // ["B"], len=1, cap=3
	b = append(b, "TT")               // [B TT], len=2, cap=3
	fmt.Println(c)                    // [A B TT E]
	fmt.Println(b)                    // [B TT]
}
