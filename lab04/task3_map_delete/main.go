package main

import "fmt"

func main() {
	people := map[string]int{
		"Анна":  21,
		"Олег":  23,
		"Света": 18,
	}

	name := "Олег"

	if _, exists := people[name]; exists {
		delete(people, name)
		fmt.Println(name, "удалён из карты")
	}

	fmt.Println("Текущая карта:", people)
}
