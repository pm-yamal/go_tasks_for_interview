// Что выведет код

package main

import "fmt"

type Person struct {
	Name string
}

func changeName(person *Person) {
	person = &Person{
		"Alice",
	}
}

func main() {
	person := &Person{
		"Bob",
	}
	fmt.Println(person.Name) // Bob
	changeName(person)
	fmt.Println(person.Name) // Bob
}

// Функция changeName ничего не возвращает, все изменения остаются локально в функции
