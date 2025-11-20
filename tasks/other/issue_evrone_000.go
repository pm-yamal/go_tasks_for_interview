// Чей Get вызовется, структуры А или структуры B?

package main

type B struct {
	Name string
}

func (b *B) Get() {}

type A struct {
	B    // Встраивание структуры B
	Name string
}

func (a *A) Get() {}

func main() {
	a := A{}
	a.Get() // Вывод: A.Get called
}

// Вызовется метод Get структуры A
