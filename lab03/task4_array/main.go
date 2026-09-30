package main

import "fmt"

func main() {
	var arr [5]int

	fmt.Println("Введите 5 целых чисел:")

	for i := range arr {
		fmt.Scan(&arr[i])
	}

	fmt.Println("Массив:", arr)
}
