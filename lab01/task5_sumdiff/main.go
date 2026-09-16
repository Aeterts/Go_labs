package main

import "fmt"

func SumDiff(A, B float64) (Sum float64, Diff float64) {
	Sum = A + B
	Diff = A - B

	return
}

func main() {
	var A, B float64

	fmt.Print("Первое число: ")
	fmt.Scan(&A)
	fmt.Print("Второе число: ")
	fmt.Scan(&B)

	S, D := SumDiff(A, B)

	fmt.Printf("Сумма = %.2f, разность = %.2f\n", S, D)
}
