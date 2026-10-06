package main

import "fmt"

func main() {
	const size = 3
	var arr [size]int

	fmt.Printf("Введите %d чисел(a): ", size)

	for i := range arr {
		fmt.Scan(&arr[i])
	}

	reversed := make([]int, size)

	for i, v := range arr {
		reversed[size-1-i] = v
	}

	fmt.Println("В обратном порядке:", reversed)
}
