package main

import "fmt"

func AvgTwo(X, Y float64) float64 {
	return (X + Y) / 2
}

func main() {
	var X, Y float64

	fmt.Print("Введите два числа: ")
	fmt.Scan(&X, &Y)
	fmt.Printf("Среднее значение: %.2f\n", AvgTwo(X, Y))
}
