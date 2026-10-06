package main

import "fmt"

func main() {
	people := make(map[string]int)
	people["Анна"] = 21
	people["Святогор"] = 23
	people["Родион"] = 18

	for name, age := range people {
		fmt.Printf("%s: %d лет\n", name, age)
	}
}
