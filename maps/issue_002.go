// Что выведет код
package main

import "fmt"

func main() {
	var friendsOfDima []string
	friendsOfSema := make([]string, 3)                              // ["", "", ""], len=3, cap=3
	friendsOfDima = append(friendsOfDima, "Костя", "Семен", "Таня") // len=3, cap=3
	friendsOfSema = append(friendsOfSema, "Валера", "Таня", "Dima") // len=6, cap=6
	friends := map[string][]string{
		"Dima":  friendsOfDima, // ["Костя", "Семен", "Таня"], len=3, cap=3
		"Sema":  friendsOfSema, // ["", "", "", "Валера", "Таня", "Dima"], len=6, cap=6
		"Костя": nil,
	}
	_, value := friends["Костя"]
	fmt.Println(value, " ") // true
	delete(friends, "Dima")
	fmt.Println(friendsOfSema[3]) // "Валера"
}

// Выведет: true, Валера
