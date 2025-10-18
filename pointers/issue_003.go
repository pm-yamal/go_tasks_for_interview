// Исправить код

package main

import "fmt"

type Person2 struct {
	Name string
}

func changeName2() *Person2 {
	return &Person2{
		"Alice",
	}
}

func main() {
	person := &Person2{
		"Bob",
	}
	fmt.Println(person.Name) // Bob
	person = changeName2()
	fmt.Println(person.Name) // Alice
}

/* Возврат из функции changeName2 изменяет поле Name экземпляра person структуры Person1 в main.
Ключевые различия между подходами:
1. Модификация через указатель (person.Name = "Alice"):
- Один объект в памяти
- Изменяется существующий объект
- Не требует присваивания при вызове
2. Создание и возврат нового объекта (return &Person{Name: "Alice"}):
- Два объекта в памяти (старый и новый)
- Исходный объект остаётся неизменным
- Требует присваивания при вызове: person = changeName(person)
- Старый объект может быть собран сборщиком мусора, если на него больше нет ссылок
Оба подхода имеют право на существование в зависимости от того, что вы хотите достичь в своём коде.
*/
