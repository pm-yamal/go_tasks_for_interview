// Исправить код

package main

import "fmt"

type Person3 struct {
	Name string
}

func changeName3(person *Person3) {
	*person = Person3{
		"Alice",
	}
}

func main() {
	person := &Person3{
		"Bob",
	}
	fmt.Println(person.Name) // Bob
	changeName3(person)
	fmt.Println(person.Name) // Alice
}

/*
Функция принимает указатель на Person3 (*Person3) как параметр.
Внутри функции происходит разыменование указателя (*person), и в память, на которую указывает person,
записывается новая структура Person3 с полем Name, равным "Alice".
Это означает, что исходная структура, на которую указывает person, полностью заменяется новой.
*/
