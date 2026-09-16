package main

import "fmt"

func Average(Nums []float64) float64 {
	Total := 0.0

	for _, n := range Nums {
		Total += n
	}

	return Total / float64(len(Nums))
}

func main() {
	Nums := make([]float64, 3)

	fmt.Print("Введите три числа: ")
	fmt.Scan(&Nums[0], &Nums[1], &Nums[2])
	fmt.Printf("Среднее значение: %.2f\n", Average(Nums))
}
