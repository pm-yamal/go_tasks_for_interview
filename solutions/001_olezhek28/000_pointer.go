package main

import "fmt"

type User struct {
	Name string
}

func updateUser(u User) {
	u.Name = "Таненбаум"
	fmt.Println("Имя внутри функции [updateUser]: ", u.Name)
}

func resetUser(u *User) {
	u.Name = "Безымянный"
	fmt.Println("Имя внутри функции [resetUser]: ", u.Name)
}

func main() {
	user := User{Name: "Олег"}
	fmt.Println("Имя до обновления: ", user.Name)

	updateUser(user)
	fmt.Println("Имя после обновления: ", user.Name)

	resetUser(&user)
	fmt.Println("Имя после сброса: ", user.Name)
}
