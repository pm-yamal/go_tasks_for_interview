// Ревью кода.
// Доп. условие: если какая - либо url вернулась с ошибкой, то программа должна быть немедленно завершена.

package main

import (
	"fmt"
	"net/http"
	"time"
)

func main() {
	urls := []string{
		"https://www.lamoda.com/",
		"https://www.yandex.ru/",
		"https://www.mail.ru",
		"https://www.google.com",
	}

	for _, url := range urls {
		go func(url string) {
			fmt.Printf("Fetching %s...\n", url)

			err := fetchUrl(url)
			if err != nil {
				fmt.Printf("Error fetching %s: %v\n", url, err)
				return
			}

			fmt.Printf("Fetched %s\n", url)
		}(url)
	}

	fmt.Println("All requests launched!")
	time.Sleep(400 * time.Millisecond)
	fmt.Println("Program finished.")
}

func fetchUrl(url string) error {
	// Подробная реализация опущена и не относится к теме задачи
	_, err := http.Get(url)
	return err
}
