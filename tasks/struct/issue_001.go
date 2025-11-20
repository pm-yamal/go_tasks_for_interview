// Что выедет и почему

package main

import "fmt"

type S1 struct {
	a int
}

func (s *S1) f1() {
	s.a = s.a * 2
	fmt.Println(s.a)
}

type S2 struct {
	S1
	b int
}

func (s *S2) f2() {
	s.b = s.b + 2
	fmt.Println(s.b)
}

func main() {
	k1 := S1{5}
	k2 := S2{S1{5}, 10}
	k1.f1()
	k2.f2()
	k2.f1()
}
