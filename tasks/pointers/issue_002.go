// Исправить код

package main

import "fmt"

type Person1 struct {
	Name string
}

func changeName1(person *Person1) {
	person.Name = "Alice"
}

func main() {
	person := &Person1{
		"Bob",
	}
	fmt.Println(person.Name) // Bob
	changeName1(person)
	fmt.Println(person.Name) // Alice
}

/* Изменение поля person.Name = "Alice" внутри функции changeName1 изменяет поле Name экземпляра person структуры Person1 в main.
Это ключевая концепция работы с указателями в Go: хотя указатель передаётся по значению (копируется),
обе копии указывают на одну и ту же область памяти, на один и тот же объект данных.
Поэтому изменения, сделанные через один указатель, видны через другой.
*/
