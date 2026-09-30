package main

import "fmt"

func main() {
	var (
		Year       int     = 2005
		Weight     float64 = 65.3
		City       string  = "Казань"
		bIsWorking bool    = false
	)

	fmt.Printf("Год рождения: %d\n", Year)
	fmt.Printf("Вес: %.1f\n", Weight)
	fmt.Printf("Город: %s\n", City)
	fmt.Printf("Работает: %t\n", bIsWorking)
}
