package main

import "fmt"

func main() {
	Login := "Student01"
	Score := 87
	Rating := 4.6
	Active := true

	fmt.Printf("Логин: %s, баллы: %d, рейтинг: %.1f, активен: %t\n", Login, Score, Rating, Active)
}
