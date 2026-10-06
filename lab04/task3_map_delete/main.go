package main

import "fmt"

func main() {
	people := map[string]int{
		"Анна":     21,
		"Святогор": 23,
		"Родион":   18,
	}

	name := "Святогор"

	if _, exists := people[name]; exists {
		delete(people, name)
		fmt.Println(name, "удалён из карты")
	}

	fmt.Println("Текущая карта:", people)
}
