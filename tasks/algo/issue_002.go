/* Написать функцию, которая будет проверять скобки. Дана строка, содержащая символы (){}.
Нужно определить, является ли входная строка сбалансированной с точки зрения скобок.
Тесты: 	* Input: (({})), Output: true
 		* Input: (({)}), Output: false
 		* Input: ((()), Output: false
*/

package main

import "fmt"

func isBalanced(s string) bool {
	sliceBracket := []rune{} // пустой слайс, куда запишем только скобки '(' и '{'
	for _, char := range s {
		switch char {
		case '(', '{':
			sliceBracket = append(sliceBracket, char)
		case ')':
			if len(sliceBracket) == 0 || sliceBracket[len(sliceBracket)-1] != '(' { // проверка краевых случаев
				return false
			}
			sliceBracket = sliceBracket[:len(sliceBracket)-1] // если нашли пару, то отрезаем из общего слайса
		case '}':
			if len(sliceBracket) == 0 || sliceBracket[len(sliceBracket)-1] != '{' { // проверка краевых случаев
				return false
			}
			sliceBracket = sliceBracket[:len(sliceBracket)-1] // если нашли пару, то отрезаем из общего слайса
		}
	}
	return len(sliceBracket) == 0 // по итогу, если все пары схлопнулись, то слайс должен быть пустым
}

func main() {
	result1 := isBalanced("(({}))")
	result2 := isBalanced("({")
	result3 := isBalanced("((())")
	fmt.Println(result1, result2, result3)
}

/*
Пример_1 (true):
Символ | Действие              | Стек после
-------|----------------------|-------------
'('    | Добавить в стек      | ['(']
'('    | Добавить в стек      | ['(', '(']
'{'    | Добавить в стек      | ['(', '(', '{']
'}'    | Найти пару для '{'   | ['(', '(']     ← убрали '{'
')'    | Найти пару для '('   | ['(']          ← убрали '('
')'    | Найти пару для '('   | []             ← убрали '('
Результат: стек пустой → true

Пример_2 (false):
Символ | Действие              | Стек после
-------|----------------------|-------------
'('    | Добавить в стек      | ['(']
'('    | Добавить в стек      | ['(', '(']
'{'    | Добавить в стек      | ['(', '(', '{']
')'    | Ищем пару для ')'    | Ошибка! ← последний элемент '{', а не '('
Результат: false (неправильный порядок)
*/
