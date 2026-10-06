package main

import "fmt"

func avgAge(m map[string]int) float64 {
	sum, count := 0, 0

	for _, v := range m {
		sum += v
		count++
	}

	return float64(sum) / float64(count)
}

func main() {
	people := map[string]int{
		"Анна":     21,
		"Святогор": 23,
		"Родион":   18,
	}

	fmt.Printf("Средний возраст: %.2f\n", avgAge(people))
}
