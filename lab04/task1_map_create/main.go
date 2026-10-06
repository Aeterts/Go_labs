package main

import "fmt"

func main() {
	people := make(map[string]int)
	people["Анна"] = 21
	people["Олег"] = 23
	people["Света"] = 18

	for name, age := range people {
		fmt.Printf("%s: %d лет\n", name, age)
	}
}
